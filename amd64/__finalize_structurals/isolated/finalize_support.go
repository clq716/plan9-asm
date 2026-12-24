package simdjson

import "unsafe"

// Caller wrappers implemented in caller_finalize_amd64.s (extracted upstream
// _finalize_structurals and a test-only AVX-512 register-loading trampoline).
//
//go:noescape
func _finalize_structurals(structurals_in, whitespace, quote_mask, quote_bits uint64, prev_iter_ends_pseudo_pred unsafe.Pointer) (structurals uint64)

//go:noescape
func _finalize_structurals_avx512(structurals_in, whitespace, quote_mask, quote_bits uint64, prev_iter_ends_pseudo_pred unsafe.Pointer) (structurals uint64)
