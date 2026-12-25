package mldsa

import (
	"unsafe"

	"plan9asm/arm64/internal/golden"
	"plan9asm/arm64/simpleBitPack4BitsHighBitsGamma32AVX2/upstream"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: simpleBitPack4BitsHighBitsGamma32NEON},
}

// portOther is the NEON version of gmsm, for the benchmark.
var portOther portFn = func(dst *byte, f *fieldElement) {
	upstream.SimpleBitPack4BitsHighBitsGamma32NEON(unsafe.Pointer(dst), unsafe.Pointer(f))
}
