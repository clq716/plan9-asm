//go:build plan9_record

package simdjson

import "plan9asm/internal/golden"

// Only the AVX-512 path calls __init_odd_backslash_sequences_avx512.
var impls = []golden.Impl[portFn]{
	{Name: "avx512", Need: "avx512f avx512bw", Fn: find_odd_backslash_sequences_avx512},
}
