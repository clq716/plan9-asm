package mldsa

import (
	"unsafe"

	"plan9asm/crypto/internal/golden"
	"plan9asm/crypto/corpus/usehintpolygamma88avx2/gmsm_mldsa/arm64/upstream"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: useHintPolyGamma88NEON},
}

// portOther is the NEON version of gmsm, for the benchmark.
var portOther portFn = func(h, r, out *fieldElement) {
	upstream.UseHintPolyGamma88ARM64(unsafe.Pointer(h), unsafe.Pointer(r), unsafe.Pointer(out))
}
