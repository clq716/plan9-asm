package mldsa

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2", Fn: simpleBitPack6BitsHighBitsGamma88AVX2},
}

var portOther portFn
