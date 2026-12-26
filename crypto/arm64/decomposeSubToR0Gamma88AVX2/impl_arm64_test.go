package mldsa

import (
	"unsafe"

	"plan9asm/arm64/decomposeSubToR0Gamma88AVX2/upstream"
	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: decomposeSubToR0Gamma88NEON},
}

// portOther is the NEON version of gmsm, for the benchmark.
var portOther portFn = func(w, cs2 *fieldElement, out *int32) {
	upstream.DecomposeSubToR0Gamma88ARM64(unsafe.Pointer(w), unsafe.Pointer(cs2), unsafe.Pointer(out))
}
