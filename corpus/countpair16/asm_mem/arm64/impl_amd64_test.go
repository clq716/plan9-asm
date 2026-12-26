//go:build plan9_record

package mem

import (
	_ "unsafe" // for go:linkname

	"plan9asm/internal/golden"
)

// portX86 stands in for github.com/segmentio/asm/cpu.X86, which the assembly
// reads. Bit 8 selects the AVX2 path.
//
//go:linkname portX86 github.com/segmentio/asm/cpu.X86
var portX86 uint64

var impls = []golden.Impl[portFn]{
	{Name: "generic", Need: "sse4_1", Enable: func() { portX86 = 0 }, Fn: countPair16},
	{Name: "avx2", Need: "avx2 popcnt", Enable: func() { portX86 = 1 << 8 }, Fn: countPair16},
}
