package simdjson

// _find_newline_delimiters returns the mask of the newlines among the first 64
// bytes of raw (bit i for raw[i]), without the positions set in quoteMask.
//
// len(raw) >= 64 must hold; it is not checked. It consists of the macros
// INIT_NEWLINE_DELIMITERS and FIND_NEWLINE_DELIMITERS, which stand for
// __init_newline_delimiters_avx512 and __find_newline_delimiters: use them
// directly when the mask is needed inside another assembly loop.
//
//go:noescape
func _find_newline_delimiters(raw []byte, quoteMask uint64) (mask uint64)
