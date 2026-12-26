package mldsa

import (
	"unsafe"

	"plan9asm/crypto/internal/golden"
	"plan9asm/crypto/corpus/usehintpolygamma32avx2/gmsm_mldsa/arm64/upstream"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: useHintPolyGamma32NEON},
}

// portOther is the NEON version of gmsm, for the benchmark.
var portOther portFn = func(h, r, out *fieldElement) {
	upstream.UseHintPolyGamma32ARM64(unsafe.Pointer(h), unsafe.Pointer(r), unsafe.Pointer(out))
}
