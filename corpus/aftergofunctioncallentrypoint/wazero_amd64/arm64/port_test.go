//go:build arm64 || plan9_record

package amd64

import (
	"runtime"
	"strings"
	"syscall"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(executable *byte, executionContextPtr uintptr, stackPointer, framePointer uintptr)

// portRec is written by the machine code of portStub; lr only on arm64.
var portRec struct{ context, sp, fp, lr uint64 }

// portCode makes machine code executable. The memory is writable first and becomes
// executable afterwards; on arm64 the kernel then synchronizes the instruction
// cache.
func portCode(t testing.TB, code []byte) *byte {
	m, err := syscall.Mmap(-1, 0, 65536, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANONYMOUS)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { syscall.Munmap(m) })
	copy(m, code)
	if err := syscall.Mprotect(m, syscall.PROT_READ|syscall.PROT_EXEC); err != nil {
		t.Fatal(err)
	}
	return &m[0]
}

func portPtr(x uint64) unsafe.Pointer { return *(*unsafe.Pointer)(unsafe.Pointer(&x)) }

// The machine code runs on this stack, which is not that of the goroutine.
var portStack [8192]uint64

func TestPort(t *testing.T) {
	code := portCode(t, portStub(uint64(uintptr(unsafe.Pointer(&portRec)))))
	base := uint64(uintptr(unsafe.Pointer(&portStack))+15) &^ 15
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for i := 0; i < 200; i++ {
			ctx := golden.Place[uint64](i, 8)
			golden.Fill(rng, ctx)
			old := append([]uint64(nil), ctx...)
			at, fp := 32768+rng.Uint64()%2000*16, rng.Uint64()
			var local byte
			portRec.context, portRec.sp, portRec.fp, portRec.lr = 0, 0, 0, 0
			context := uintptr(unsafe.Pointer(&ctx[0]))
			c := rec.Case(im.Name, "switch", old, at, fp)
			im.Fn(code, context, uintptr(base+at), uintptr(fp))
			if portRec.context != uint64(context) || portRec.sp != base+at {
				t.Fatalf("%s: the machine code got context %#x and SP %#x, want %#x and %#x", im.Name, portRec.context, portRec.sp, context, base+at)
			}
			ret, fault := portSaved(ctx, fp)
			if fault != "" {
				t.Fatalf("%s: %s", im.Name, fault)
			}
			// The saved values belong to the caller: a small distance below its
			// variables, and an address in the wrapper that Go puts around assembly.
			if below := uint64(uintptr(unsafe.Pointer(&local))) - ctx[3]; below > 4096 {
				t.Fatalf("%s: saved SP %#x is %d bytes below the caller's variable", im.Name, ctx[3], int64(below))
			}
			if fn := runtime.FuncForPC(uintptr(ret)); fn == nil || !strings.HasSuffix(fn.Name(), ".afterGoFunctionCallEntrypoint") {
				t.Fatalf("%s: saved return address %#x is not in the caller", im.Name, ret)
			}
			for j := range ctx {
				if ctx[j] != old[j] && (j < 2 || j > 4) {
					t.Fatalf("%s: context word %d was overwritten", im.Name, j)
				}
			}
			ctx[2], ctx[3], ctx[4] = 0, 0, 0 // addresses, different in every run
			c.Out(portRec.sp-base, portRec.context == uint64(context), ctx)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	code := portCode(b, portReturn)
	base := uintptr(unsafe.Pointer(&portStack)) &^ 15
	var ctx [8]uint64
	golden.Bench(b, impls, "enter+return", 0, func(fn portFn, N int) {
		p := uintptr(unsafe.Pointer(&ctx[0]))
		for i := 0; i < N; i++ {
			fn(code, p, base+32768, 0)
		}
		runtime.KeepAlive(&ctx)
	})
}
