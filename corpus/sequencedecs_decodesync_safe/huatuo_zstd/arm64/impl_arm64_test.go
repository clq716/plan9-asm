package zstd

import (
	"runtime"
	"syscall"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
	"plan9asm/corpus/sequencedecs_decodesync_safe/huatuo_zstd/arm64/upstream"
)

var impls = []golden.Impl[portFn]{{Name: "sve", Need: "sve", Fn: sequenceDecs_decodeSync_safeSVE}}

func init() {
	portOther = func(s *sequenceDecs, br *bitReader, ctx *decodeSyncAsmContext) int {
		return upstream.DecodeSync(unsafe.Pointer(s), unsafe.Pointer(br), unsafe.Pointer(ctx))
	}
}

// portVector sets the SVE vector length of this thread and returns the old one.
func portVector(bytes uintptr) uintptr {
	const prSetVL, prGetVL = 50, 51
	old, _, _ := syscall.RawSyscall(syscall.SYS_PRCTL, prGetVL, 0, 0)
	syscall.RawSyscall(syscall.SYS_PRCTL, prSetVL, bytes, 0)
	return old & 0xffff
}

// TestPortExact runs what the original does not allow: matches of 0 to 2 bytes and
// no room after the output and the literals. It also runs with 16 byte vectors.
func TestPortExact(t *testing.T) {
	if !golden.Has("sve") {
		t.Skip("no SVE")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	short := golden.Impl[portFn]{Name: "sve with 16 byte vectors", Fn: func(s *sequenceDecs, br *bitReader, ctx *decodeSyncAsmContext) int {
		old := portVector(16)
		code := impls[0].Fn(s, br, ctx)
		if now := portVector(old); now != 16 {
			t.Fatal("vector length is ", now)
		}
		return code
	}}
	rng := golden.NewRand(5)
	for i := 0; i < 120; i++ {
		kind := [...]int{0, 1, 3, 4}[i%4]
		tab := newPortTables(rng, kind, 0, func(n int) []decSymbol { return golden.Buf[decSymbol](n) })
		for k, im := range []golden.Impl[portFn]{impls[0], short, impls[0], short} {
			portCase(t, im, nil, nil, rng, tab, 1+i/2, kind, [...]int{0, 1, 5, 6}[k])
		}
	}
}
