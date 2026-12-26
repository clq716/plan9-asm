package mldsa

import (
	"unsafe"

	"plan9asm/crypto/corpus/bitunpacksignedtwopower17avx2/gmsm_mldsa/arm64/upstream"
	"plan9asm/crypto/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: bitUnpackSignedTwoPower17NEON},
}

// portOther is the NEON version of gmsm, for the benchmark.
var portOther portFn = func(b *byte, f *ringElement) {
	upstream.BitUnpackSignedTwoPower17NEON(unsafe.Pointer(b), unsafe.Pointer(f))
}
