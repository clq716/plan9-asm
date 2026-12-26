//go:build plan9_record

package simdjson

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "bmi1", Need: "bmi1", Fn: flatten_bits_incremental},
}

var sliceImpls = []golden.Impl[portSliceFn]{
	{Name: "avx2", Need: "avx2 bmi1 pclmulqdq", Fn: find_structural_bits_in_slice},
	{Name: "avx512", Need: "avx512f avx512bw bmi1 pclmulqdq", Fn: find_structural_bits_in_slice_avx512},
}
