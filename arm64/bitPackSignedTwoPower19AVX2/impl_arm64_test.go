package mldsa

import (
	"unsafe"

	"plan9asm/arm64/bitPackSignedTwoPower19AVX2/upstream"
	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: bitPackSignedTwoPower19NEON},
}

// portOther is the NEON version of gmsm, for the benchmark.
var portOther portFn = func(dst *byte, f *fieldElement) {
	upstream.BitPackSignedTwoPower19NEON(unsafe.Pointer(dst), unsafe.Pointer(f))
}
