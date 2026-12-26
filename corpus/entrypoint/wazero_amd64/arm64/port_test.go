//go:build arm64 || plan9_record

package amd64

import (
	"syscall"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(preambleExecutable, functionExecutable *byte, executionContextPtr uintptr, moduleContextPtr *byte, paramResultPtr *uint64, goAllocatedStackSlicePtr uintptr)

// portArgs are the arguments after the preamble. They are only passed on, so any
// values will do.
type portArgs struct{ function, context, module, params, stack uint64 }

// portRec is written by the machine code of portStub.
var portRec struct {
	portArgs
	sp uint64
}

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

func TestPort(t *testing.T) {
	code := portCode(t, portStub(uint64(uintptr(unsafe.Pointer(&portRec)))))
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for i := 0; i < 200; i++ {
			// Addresses as they occur, but not in the Go heap; the two that are
			// integers may be anything.
			a := portArgs{rng.Uint64()>>18 | 1<<45, rng.Uint64(), rng.Uint64()>>18 | 1<<45, rng.Uint64()>>18 | 1<<45, rng.Uint64()}
			var local byte
			portRec.portArgs, portRec.sp = portArgs{}, 0
			c := rec.Case(im.Name, "registers", a)
			im.Fn(code, (*byte)(portPtr(a.function)), uintptr(a.context), (*byte)(portPtr(a.module)), (*uint64)(portPtr(a.params)), uintptr(a.stack))
			if portRec.portArgs != a {
				t.Fatalf("%s: the machine code got %#x, want %#x", im.Name, portRec.portArgs, a)
			}
			// It runs on the stack of the caller.
			below := uint64(uintptr(unsafe.Pointer(&local))) - portRec.sp
			if below > 4096 {
				t.Fatalf("%s: stack pointer %#x, %d bytes below the caller's variable", im.Name, portRec.sp, int64(below))
			}
			c.Out(portRec.portArgs)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	code := portCode(b, portReturn)
	var x [4]uint64
	golden.Bench(b, impls, "enter+return", 0, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(code, code, uintptr(i), code, &x[0], uintptr(i))
		}
	})
}
