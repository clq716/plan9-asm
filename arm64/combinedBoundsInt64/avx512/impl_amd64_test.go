package parquet

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx512", Need: "avx512f avx512vl", Fn: combinedBoundsInt64AVX512},
}
