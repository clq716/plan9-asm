package zstd

import (
	"fmt"
	"runtime"
	"syscall"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
	"plan9asm/corpus/sequencedecs_executesimple_safe_amd64/huatuo_zstd/arm64/upstream"
)

var impls = []golden.Impl[portFn]{{Name: "sve", Need: "sve", Fn: sequenceDecs_executeSimple_safeSVE}}

func init() {
	portOther = func(ctx *executeAsmContext) bool { return upstream.ExecuteSimple(unsafe.Pointer(ctx)) }
}

// portVector sets the SVE vector length of this thread and returns the old one.
func portVector(bytes uintptr) uintptr {
	const prSetVL, prGetVL = 50, 51
	old, _, _ := syscall.RawSyscall(syscall.SYS_PRCTL, prGetVL, 0, 0)
	syscall.RawSyscall(syscall.SYS_PRCTL, prSetVL, bytes, 0)
	return old & 0xffff
}

// TestPortExact runs what the original does not allow: matches of 0 to 2 bytes,
// the offsets 0 and -1 and no room after the output and the literals. It also runs with 16 byte vectors.
func TestPortExact(t *testing.T) {
	if !golden.Has("sve") {
		t.Skip("no SVE")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rng := golden.NewRand(4)
	for i := 0; i < 600; i++ {
		x := newPortExec(rng, i, 1+rng.IntN(1+i%13), 0, i%4/3)
		lits := len(x.ctx.literals) - portSlack
		x.ctx.literals = append(golden.Place[byte](i, lits)[:0], x.ctx.literals[:lits]...)
		x.ctx.out = append(golden.Place[byte](i, x.room)[:0], x.ctx.out[:x.room]...)
		if i%16 == 0 {
			x.ctx.seqs[len(x.ctx.seqs)-1].mo = -rng.IntN(2)
		}
		name := fmt.Sprint("sve case ", i)
		if i%2 == 0 {
			x.call(t, name, impls[0].Fn, nil, "", "", false)
			continue
		}
		x.call(t, name+" with 16 byte vectors", func(ctx *executeAsmContext) bool {
			old := portVector(16)
			ok := impls[0].Fn(ctx)
			if now := portVector(old); now != 16 {
				t.Fatal("vector length is ", now)
			}
			return ok
		}, nil, "", "", false)
	}
}
