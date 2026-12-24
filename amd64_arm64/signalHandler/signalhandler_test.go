package safecopy

import (
	"encoding/binary"
	"runtime"
	"testing"
)

// Register / siginfo offsets used by the original signalHandler assembly.
type archLayout struct {
	siCode  int
	siAddr  int
	ip      int
	arg     int // REG_RAX on amd64, REG_R0 on arm64
	sig     int // REG_RDI on amd64, REG_R1 on arm64
	handled int // number of interval pairs checked by this architecture
}

func currentLayout() archLayout {
	if runtime.GOARCH == "amd64" {
		return archLayout{siCode: 0x08, siAddr: 0x10, ip: 0xa8, arg: 0x90, sig: 0x68, handled: 7}
	}
	// The arm64 body checks the first six intervals; checkXstate is amd64-only.
	return archLayout{siCode: 0x08, siAddr: 0x10, ip: 0x1b8, arg: 0xb8, sig: 0xc0, handled: 6}
}

type interval struct{ begin, end uintptr }

var intervals [7]interval

func setupIntervals() {
	const base = uintptr(0x400000)
	for i := range intervals {
		b := base + uintptr(i)*0x1000
		intervals[i] = interval{begin: b, end: b + 0x100}
	}
	memcpyBegin, memcpyEnd = intervals[0].begin, intervals[0].end
	memclrBegin, memclrEnd = intervals[1].begin, intervals[1].end
	swapUint32Begin, swapUint32End = intervals[2].begin, intervals[2].end
	swapUint64Begin, swapUint64End = intervals[3].begin, intervals[3].end
	compareAndSwapUint32Begin, compareAndSwapUint32End = intervals[4].begin, intervals[4].end
	loadUint32Begin, loadUint32End = intervals[5].begin, intervals[5].end
	checkXstateBegin, checkXstateEnd = intervals[6].begin, intervals[6].end
}

func faultAddrs() [7]uintptr {
	return [7]uintptr{faultMemcpy, faultMemclr, faultSwapUint32, faultSwapUint64, faultCASUint32, faultLoadUint32, faultCheckXstate}
}

func putU64(b []byte, off int, v uint64) { binary.LittleEndian.PutUint64(b[off:off+8], v) }
func getU64(b []byte, off int) uint64    { return binary.LittleEndian.Uint64(b[off : off+8]) }
func putI32(b []byte, off int, v int32)  { binary.LittleEndian.PutUint32(b[off:off+4], uint32(v)) }

func newCtx(l archLayout, code int32, addr, pc, arg, sig uint64) ([]byte, []byte) {
	info := make([]byte, 64)
	uctx := make([]byte, 0x200)
	putI32(info, l.siCode, code)
	putU64(info, l.siAddr, addr)
	putU64(uctx, l.ip, pc)
	putU64(uctx, l.arg, arg)
	putU64(uctx, l.sig, sig)
	return info, uctx
}

func wantDispatch(sig int32) uint64 {
	if sig == 11 { // SIGSEGV
		return 1
	}
	return 2 // SIGBUS (and any other signal follows the bus branch)
}

func TestSignalHandler(t *testing.T) {
	initSupport()
	if savedSigSegVHandler == 0 || savedSigBusHandler == 0 {
		t.Fatalf("saved handlers not initialized: segv=%#x bus=%#x", savedSigSegVHandler, savedSigBusHandler)
	}
	addrs := faultAddrs()
	for i, a := range addrs {
		if a == 0 {
			t.Fatalf("fault handler address %d not initialized", i)
		}
	}
	setupIntervals()
	l := currentLayout()
	const siAddrVal = uint64(0xdeadbeefcafebabe)
	sigs := []int32{11, 7, 4}

	// 1. Every interval: begin, begin+1, mid, end-1 are handled; end is outside.
	for i := 0; i < 7; i++ {
		in := intervals[i]
		handledInterval := i < l.handled
		cases := []struct {
			name        string
			pc          uintptr
			wantHandled bool
		}{
			{"begin", in.begin, handledInterval},
			{"begin+1", in.begin + 1, handledInterval},
			{"mid", in.begin + (in.end-in.begin)/2, handledInterval},
			{"end-1", in.end - 1, handledInterval},
			{"end", in.end, false},
		}
		for _, c := range cases {
			for _, sig := range sigs {
				info, uctx := newCtx(l, 1, siAddrVal, uint64(c.pc), 0, 0)
				dispatchResult = 0
				callSignalHandler(sig, &info[0], &uctx[0])
				if c.wantHandled {
					if dispatchResult != 0 {
						t.Errorf("interval=%d pc=%s sig=%d: unexpected original-handler dispatch=%d", i, c.name, sig, dispatchResult)
						continue
					}
					if got := getU64(uctx, l.ip); got != uint64(addrs[i]) {
						t.Errorf("interval=%d pc=%s sig=%d: IP/PC=%#x, want fault handler %#x", i, c.name, sig, got, addrs[i])
					}
					if got := getU64(uctx, l.arg); got != siAddrVal {
						t.Errorf("interval=%d pc=%s sig=%d: arg reg=%#x, want SI_ADDR %#x", i, c.name, sig, got, siAddrVal)
					}
					if got := getU64(uctx, l.sig); got != uint64(uint32(sig)) {
						t.Errorf("interval=%d pc=%s sig=%d: sig reg=%#x, want %#x", i, c.name, sig, got, uint64(uint32(sig)))
					}
				} else {
					if dispatchResult != wantDispatch(sig) {
						t.Errorf("interval=%d pc=%s sig=%d: dispatch=%d, want %d", i, c.name, sig, dispatchResult, wantDispatch(sig))
					}
					if got := getU64(uctx, l.ip); got != uint64(c.pc) {
						t.Errorf("interval=%d pc=%s sig=%d: IP/PC modified on original path: %#x", i, c.name, sig, got)
					}
					if got := getU64(uctx, l.arg); got != 0 {
						t.Errorf("interval=%d pc=%s sig=%d: arg reg modified on original path: %#x", i, c.name, sig, got)
					}
					if got := getU64(uctx, l.sig); got != 0 {
						t.Errorf("interval=%d pc=%s sig=%d: sig reg modified on original path: %#x", i, c.name, sig, got)
					}
				}
			}
		}
	}

	// 2. Outside all intervals (below, in gaps, above): original handler dispatch,
	// context fields untouched.
	outside := []uintptr{
		intervals[0].begin - 1,
		intervals[0].end,
		intervals[0].end + 1,
		intervals[1].begin - 1,
		intervals[3].end,
		intervals[5].end,
		intervals[6].end,
		intervals[6].end + 0x1000,
	}
	const argSentinel = uint64(0x1111222233334444)
	const sigSentinel = uint64(0x5555666677778888)
	for _, pc := range outside {
		for _, sig := range sigs {
			info, uctx := newCtx(l, 1, siAddrVal, uint64(pc), argSentinel, sigSentinel)
			dispatchResult = 0
			callSignalHandler(sig, &info[0], &uctx[0])
			if dispatchResult != wantDispatch(sig) {
				t.Errorf("outside pc=%#x sig=%d: dispatch=%d, want %d", pc, sig, dispatchResult, wantDispatch(sig))
			}
			if got := getU64(uctx, l.ip); got != uint64(pc) {
				t.Errorf("outside pc=%#x sig=%d: IP/PC changed to %#x", pc, sig, got)
			}
			if got := getU64(uctx, l.arg); got != argSentinel {
				t.Errorf("outside pc=%#x sig=%d: arg reg changed to %#x", pc, sig, got)
			}
			if got := getU64(uctx, l.sig); got != sigSentinel {
				t.Errorf("outside pc=%#x sig=%d: sig reg changed to %#x", pc, sig, got)
			}
		}
	}

	// 3. si_code <= 0 means a non-kernel signal: original handler dispatch even
	// when PC lies inside an interval.
	for _, code := range []int32{0, -1, -100, -2147483648} {
		for _, sig := range sigs {
			pc := intervals[0].begin + 1
			info, uctx := newCtx(l, code, siAddrVal, uint64(pc), argSentinel, sigSentinel)
			dispatchResult = 0
			callSignalHandler(sig, &info[0], &uctx[0])
			if dispatchResult != wantDispatch(sig) {
				t.Errorf("si_code=%d sig=%d: dispatch=%d, want %d", code, sig, dispatchResult, wantDispatch(sig))
			}
			if got := getU64(uctx, l.ip); got != uint64(pc) {
				t.Errorf("si_code=%d sig=%d: IP/PC changed to %#x", code, sig, got)
			}
		}
	}

	// 4. Other positive si_code values take the handled path.
	for _, code := range []int32{2, 0x80, 0x7fffffff} {
		info, uctx := newCtx(l, code, siAddrVal, uint64(intervals[0].begin+1), 0, 0)
		dispatchResult = 0
		callSignalHandler(11, &info[0], &uctx[0])
		if dispatchResult != 0 {
			t.Errorf("si_code=%d: unexpected original-handler dispatch=%d", code, dispatchResult)
		}
		if got := getU64(uctx, l.ip); got != uint64(faultMemcpy) {
			t.Errorf("si_code=%d: IP/PC=%#x, want %#x", code, got, faultMemcpy)
		}
		if got := getU64(uctx, l.arg); got != siAddrVal {
			t.Errorf("si_code=%d: arg reg=%#x, want %#x", code, got, siAddrVal)
		}
		if got := getU64(uctx, l.sig); got != 11 {
			t.Errorf("si_code=%d: sig reg=%#x, want 11", code, got)
		}
	}
}

func BenchmarkSignalHandler(b *testing.B) {
	initSupport()
	setupIntervals()
	l := currentLayout()
	const siAddrVal = uint64(0xdeadbeefcafebabe)
	pc := intervals[0].begin + 1
	info, uctx := newCtx(l, 1, siAddrVal, uint64(pc), 0, 0)
	dispatchResult = 0
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		putU64(uctx, l.ip, uint64(pc))
		callSignalHandler(11, &info[0], &uctx[0])
	}
	b.StopTimer()
	if got := getU64(uctx, l.ip); got != uint64(faultMemcpy) {
		b.Fatalf("benchmark IP/PC=%#x, want %#x", got, faultMemcpy)
	}
	if dispatchResult != 0 {
		b.Fatalf("benchmark unexpectedly dispatched to saved handler %d", dispatchResult)
	}
}
