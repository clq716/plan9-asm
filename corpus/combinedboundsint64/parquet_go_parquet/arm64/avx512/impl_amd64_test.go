//go:build plan9_record

package parquet

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx512", Need: "avx512f avx512vl", Fn: combinedBoundsInt64AVX512},
}
