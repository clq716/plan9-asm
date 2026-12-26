//go:build plan9_record

package slices

import (
	"syscall"
	"unsafe"

	"plan9asm/internal/golden"
)

// portX86 is github.com/segmentio/asm/cpu.X86, which the assembly reads: bit 8
// selects the AVX2 path. The original directory defines it as a read-only zero,
// so its page is made writable first.
//
//go:linkname portX86 github.com/segmentio/asm/cpu.X86
var portX86 uint64

func init() {
	page := uintptr(syscall.Getpagesize())
	p := unsafe.Pointer(&portX86)
	start := unsafe.Add(p, -int(uintptr(p)%page))
	if err := syscall.Mprotect(unsafe.Slice((*byte)(start), page), syscall.PROT_READ|syscall.PROT_WRITE); err != nil {
		panic(err)
	}
}

var impls = []golden.Impl[portFn]{
	{Name: "generic", Enable: func() { portX86 = 0 }, Fn: sumUint32},
	{Name: "avx2", Need: "avx2", Enable: func() { portX86 = 1 << 8 }, Fn: sumUint32},
}
