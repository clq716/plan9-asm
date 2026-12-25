package mldsa

import (
	"unsafe"

	"plan9asm/arm64/bitUnpackSignedTwoPower19AVX2/upstream"
	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: bitUnpackSignedTwoPower19NEON},
}

// portOther is the NEON version of gmsm, for the benchmark.
var portOther portFn = func(b *byte, f *ringElement) {
	upstream.BitUnpackSignedTwoPower19NEON(unsafe.Pointer(b), unsafe.Pointer(f))
}
