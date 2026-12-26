// Origin: the Go wrappers from minio/simdjson-go, find_subroutines_amd64.go (Apache-2.0).

package simdjson

import "unsafe"

// Sizes of the index buffer, as in the original.
const indexSize = 1536
const indexSizeWithSafetyBuffer = indexSize - 128

// _flatten_bits_incremental appends the distance from each set bit of mask to the
// previous one to the []uint32 at base_ptr, starting at index *pbase (an int),
// which is updated. The first distance includes *carried (a uint64), the number of
// positions since the last set bit of the previous masks. *position (a uint64) is
// the position of the last set bit and starts at ^0.
//
// Room for one entry per set bit is needed, up to 64; it is not checked, and nothing
// is written beyond. Needs SVE.
//
//go:noescape
func _flatten_bits_incremental(base_ptr, pbase unsafe.Pointer, mask uint64, carried unsafe.Pointer, position unsafe.Pointer)

func flatten_bits_incremental(base *[indexSize]uint32, base_index *int, mask uint64, carried *int, position *uint64) {
	_flatten_bits_incremental(unsafe.Pointer(&(*base)[0]), unsafe.Pointer(base_index), mask, unsafe.Pointer(carried), unsafe.Pointer(position))
}

// _find_structural_bits_in_slice is the first stage of the JSON parser: for each
// 64-byte block of the len bytes at buf it finds the structural characters, opening
// quotes and first characters of other values (with ndjson != 0 also the newlines
// outside quotes) and appends their distances like _flatten_bits_incremental. An
// incomplete last block is filled up with spaces; nothing beyond len is read.
//
// It stops after the block in which *index reaches indexes_len, or at the end, and
// returns the number of bytes processed. The output needs room for 64 entries after
// indexes_len-1. Up to 8 entries from the final *index on may receive garbage.
//
// All state is uint64 (*index int): *p3 (0 or 1) = the previous block ended in an odd
// number of backslashes, *prev_iter_inside_quote (0 or all ones), *error_mask = sticky
// mask of control characters inside quotes, *prev_iter_ends_pseudo_pred (0 or 1, start
// with 1), *carried and *position as in _flatten_bits_incremental.
//
// All helpers of the original are inlined. The scratch pointers of the AVX2 variant
// (quote_bits, whitespace, structurals_in) are not needed.
// Needs SVE and PMULL.
//
//go:noescape
func _find_structural_bits_in_slice(buf unsafe.Pointer, len uint64, p3, prev_iter_inside_quote, error_mask, prev_iter_ends_pseudo_pred, indexes, index unsafe.Pointer, indexes_len uint64, carried, position unsafe.Pointer, ndjson uint64) (processed uint64)

func find_structural_bits_in_slice(buf []byte, prev_iter_ends_odd_backslash *uint64,
	prev_iter_inside_quote, error_mask *uint64,
	prev_iter_ends_pseudo_pred *uint64,
	indexes *[indexSize]uint32, index *int, carried *uint64, position *uint64,
	ndjson uint64) (processed uint64) {

	if len(buf) == 0 {
		return 0
	}

	return _find_structural_bits_in_slice(unsafe.Pointer(&buf[0]), uint64(len(buf)), unsafe.Pointer(prev_iter_ends_odd_backslash),
		unsafe.Pointer(prev_iter_inside_quote), unsafe.Pointer(error_mask),
		unsafe.Pointer(prev_iter_ends_pseudo_pred),
		unsafe.Pointer(&(*indexes)[0]), unsafe.Pointer(index), indexSizeWithSafetyBuffer,
		unsafe.Pointer(carried), unsafe.Pointer(position),
		ndjson)
}
