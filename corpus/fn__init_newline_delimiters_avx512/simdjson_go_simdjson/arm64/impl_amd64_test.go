//go:build plan9_record

package simdjson

import "plan9asm/internal/golden"

// Only the AVX-512 path calls __init_newline_delimiters_avx512.
var impls = []golden.Impl[portFn]{
	{Name: "avx512", Need: "avx512f avx512bw bmi1", Fn: _find_newline_delimiters_avx512},
}
