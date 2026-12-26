package mldsa

import (
	"unsafe"

	"plan9asm/crypto/corpus/bitpacksignedtwopower17avx2/gmsm_mldsa/arm64/upstream"
	"plan9asm/crypto/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: bitPackSignedTwoPower17NEON},
}

// portOther is the NEON version of gmsm, for the benchmark.
var portOther portFn = func(dst *byte, f *fieldElement) {
	upstream.BitPackSignedTwoPower17NEON(unsafe.Pointer(dst), unsafe.Pointer(f))
}
