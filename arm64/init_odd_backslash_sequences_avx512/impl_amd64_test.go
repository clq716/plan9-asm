package simdjson

import "plan9asm/arm64/internal/golden"

// Only the AVX-512 path calls __init_odd_backslash_sequences_avx512.
var impls = []golden.Impl[portFn]{
	{Name: "avx512", Need: "avx512f avx512bw", Fn: find_odd_backslash_sequences_avx512},
}
