//go:build plan9_record

package simdjson

import "plan9asm/internal/golden"

// Only the AVX-512 path calls __init_quote_mask_and_bits_avx512.
var impls = []golden.Impl[portFn]{
	{Name: "avx512", Need: "avx512f avx512bw pclmulqdq", Fn: portAccumulate},
}

// The AVX-512 variant accumulates the errors in K4, which its caller clears for
// each block and returns; add them to the previous ones as its slice loop does.
func portAccumulate(buf []byte, odd_ends uint64, prev_iter_inside_quote, quote_bits, error_mask *uint64) uint64 {
	var e uint64
	quote_mask := find_quote_mask_and_bits_avx512(buf, odd_ends, prev_iter_inside_quote, quote_bits, &e)
	*error_mask |= e
	return quote_mask
}
