package mldsa

import (
	"unsafe"

	"plan9asm/crypto/internal/golden"
	"plan9asm/crypto/corpus/makehintpolygamma32avx2/gmsm_mldsa/arm64/upstream"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: makeHintPolyGamma32NEON},
}

// portOther is the NEON version of gmsm, for the benchmark.
var portOther portFn = func(ct0, cs2, w, hint *fieldElement) {
	upstream.MakeHintPolyGamma32NEON(unsafe.Pointer(ct0), unsafe.Pointer(cs2), unsafe.Pointer(w), unsafe.Pointer(hint))
}
