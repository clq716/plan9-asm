//go:build plan9_record

package simdjson

import "plan9asm/internal/golden"

// Only the AVX-512 path calls __init_whitespace_and_structurals_avx512.
var impls = []golden.Impl[portFn]{
	{Name: "avx512", Need: "avx512f avx512bw", Fn: find_whitespace_and_structurals_avx512},
}
