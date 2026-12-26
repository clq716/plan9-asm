package mldsa

import (
	"unsafe"

	"plan9asm/crypto/corpus/decomposesubtor0gamma88avx2/gmsm_mldsa/arm64/upstream"
	"plan9asm/crypto/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: decomposeSubToR0Gamma88NEON},
}

// portOther is the NEON version of gmsm, for the benchmark.
var portOther portFn = func(w, cs2 *fieldElement, out *int32) {
	upstream.DecomposeSubToR0Gamma88ARM64(unsafe.Pointer(w), unsafe.Pointer(cs2), unsafe.Pointer(out))
}
