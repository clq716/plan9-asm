package simdjson

import "unsafe"

// _finalize_structurals combines the masks of one 64-byte block of JSON into the
// final mask of structural characters, opening quotes and first characters of
// other values. *prev_iter_ends_pseudo_pred (a uint64) carries one bit from block
// to block: it is ORed in as a whole word and replaced by 0 or 1.
//
// The function consists of the macro FINALIZE_STRUCTURALS (ten instructions, all
// arguments in registers), which stands for __finalize_structurals and
// __finalize_structurals_avx512. A call from Go costs more than the work; use the
// macro inside an assembly loop.
//
//go:noescape
func _finalize_structurals(structurals_in, whitespace, quote_mask, quote_bits uint64, prev_iter_ends_pseudo_pred unsafe.Pointer) (structurals uint64)
