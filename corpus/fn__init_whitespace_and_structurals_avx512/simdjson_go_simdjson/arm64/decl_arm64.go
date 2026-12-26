package simdjson

import "unsafe"

// _find_whitespace_and_structurals classifies the 64 bytes at input: bit i of the
// uint64 at whitespace is set if byte i is a space, tab, LF or CR, bit i of the
// uint64 at structurals if it is one of { } [ ] : and the comma.
//
// It consists of the macros INIT_WHITESPACE_AND_STRUCTURALS, the port of
// __init_whitespace_and_structurals_avx512 and subject of this directory, and
// FIND_WHITESPACE_AND_STRUCTURALS, which uses its constants. Inside another
// assembly loop use them directly, with INIT in front of the loop.
//
//go:noescape
func _find_whitespace_and_structurals(input, whitespace, structurals unsafe.Pointer)

// find_whitespace_and_structurals needs len(buf) >= 64; it is not checked.
func find_whitespace_and_structurals(buf []byte, whitespace, structurals *uint64) {
	_find_whitespace_and_structurals(unsafe.Pointer(&buf[0]), unsafe.Pointer(whitespace), unsafe.Pointer(structurals))
}
