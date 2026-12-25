package simdjson

import "unsafe"

// _find_odd_backslash_sequences marks the bytes among the 64 at p1 that follow a
// sequence of backslashes of odd length, that is the escaped characters other than
// backslashes. The uint64 at p3 says whether the previous block ended in such a
// sequence (0 or 1, no other values) and is updated for the next block.
//
// It consists of the macros INIT_ODD_BACKSLASH_SEQUENCES (the port of
// __init_odd_backslash_sequences_avx512), BACKSLASH_MASK and ODD_ENDS: use them
// directly inside another assembly loop, with INIT in front of the loop.
//
//go:noescape
func _find_odd_backslash_sequences(p1, p3 unsafe.Pointer) (result uint64)

// find_odd_backslash_sequences needs len(buf) >= 64; it is not checked.
func find_odd_backslash_sequences(buf []byte, prev_iter_ends_odd_backslash *uint64) uint64 {
	return _find_odd_backslash_sequences(unsafe.Pointer(&buf[0]), unsafe.Pointer(prev_iter_ends_odd_backslash))
}
