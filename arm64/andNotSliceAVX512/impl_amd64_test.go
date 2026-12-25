package roaring

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{{Name: "avx512", Need: "avx2 avx512f", Fn: andNotSliceAVX512}}
