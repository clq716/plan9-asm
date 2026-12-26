//go:build plan9_record

package calc

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx", Need: "avx", Fn: __sparseNeighbors32_AVX},
	{Name: "avx512", Need: "avx512f popcnt", Fn: __sparseNeighbors32_AVX512},
	{Name: "avx512vl", Need: "avx512f avx512vl popcnt", Fn: __sparseNeighbors32_AVX512VL},
}
