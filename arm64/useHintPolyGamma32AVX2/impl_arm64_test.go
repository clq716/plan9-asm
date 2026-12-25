package mldsa

import (
	"unsafe"

	"plan9asm/arm64/internal/golden"
	"plan9asm/arm64/useHintPolyGamma32AVX2/upstream"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: useHintPolyGamma32NEON},
}

// portOther is the NEON version of gmsm, for the benchmark.
var portOther portFn = func(h, r, out *fieldElement) {
	upstream.UseHintPolyGamma32ARM64(unsafe.Pointer(h), unsafe.Pointer(r), unsafe.Pointer(out))
}
