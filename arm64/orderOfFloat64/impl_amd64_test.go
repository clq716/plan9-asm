package parquet

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "scalar", Enable: func() { hasAVX512VL = false }, Fn: orderOfFloat64},
	{Name: "avx512", Need: "avx512f avx512vl avx512dq", Enable: func() { hasAVX512VL = true }, Fn: orderOfFloat64},
}
