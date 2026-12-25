package mldsa

import (
	"unsafe"

	"plan9asm/arm64/internal/golden"
	"plan9asm/arm64/simpleBitPack6BitsHighBitsGamma88AVX2/upstream"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: simpleBitPack6BitsHighBitsGamma88NEON},
}

// portOther is the NEON version of gmsm, for the benchmark.
var portOther portFn = func(dst *byte, f *fieldElement) {
	upstream.SimpleBitPack6BitsHighBitsGamma88NEON(unsafe.Pointer(dst), unsafe.Pointer(f))
}
