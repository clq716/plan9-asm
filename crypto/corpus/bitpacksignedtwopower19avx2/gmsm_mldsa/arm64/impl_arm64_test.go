package mldsa

import (
	"unsafe"

	"plan9asm/crypto/corpus/bitpacksignedtwopower19avx2/gmsm_mldsa/arm64/upstream"
	"plan9asm/crypto/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: bitPackSignedTwoPower19NEON},
}

// portOther is the NEON version of gmsm, for the benchmark.
var portOther portFn = func(dst *byte, f *fieldElement) {
	upstream.BitPackSignedTwoPower19NEON(unsafe.Pointer(dst), unsafe.Pointer(f))
}
