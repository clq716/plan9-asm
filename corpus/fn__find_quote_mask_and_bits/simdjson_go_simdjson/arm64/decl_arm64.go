// Origin: the Go wrappers from minio/simdjson-go, find_subroutines_amd64.go (Apache-2.0).

package simdjson

import "unsafe"

// _find_quote_mask_and_bits finds the quoted parts of the 64 bytes at input.
//
// The uint64 at quote_bits receives the positions of the double quotes that are
// not set in odd_ends. The result marks the bytes inside quotes, including the
// opening and excluding the closing quote. The uint64 at prev_iter_inside_quote
// says whether the block starts inside quotes (0 or all ones) and is updated for
// the next block. Bytes below 0x20 inside quotes are added to the uint64 at
// error_mask, which the caller must clear once.
//
// It consists of the macros INIT_QUOTE_MASK_AND_BITS and FIND_QUOTE_MASK_AND_BITS,
// which stand for __init_quote_mask_and_bits_avx512 and __find_quote_mask_and_bits:
// use them directly inside another assembly loop. Needs PMULL.
//
//go:noescape
func _find_quote_mask_and_bits(input unsafe.Pointer, odd_ends uint64, prev_iter_inside_quote, quote_bits, error_mask unsafe.Pointer) (quote_mask uint64)

// find_quote_mask_and_bits needs len(buf) >= 64; it is not checked.
func find_quote_mask_and_bits(buf []byte, odd_ends uint64, prev_iter_inside_quote, quote_bits, error_mask *uint64) (quote_mask uint64) {
	return _find_quote_mask_and_bits(unsafe.Pointer(&buf[0]), odd_ends, unsafe.Pointer(prev_iter_inside_quote), unsafe.Pointer(quote_bits), unsafe.Pointer(error_mask))
}
