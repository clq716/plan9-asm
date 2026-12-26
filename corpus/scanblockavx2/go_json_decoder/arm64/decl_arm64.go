package decoder

import "unsafe"

// scanMasks has bit i set if byte i of the block is the character.
type scanMasks struct {
	quote     uint64 // '"'
	backslash uint64 // '\\'
	open      uint64 // '[' or '{'
	close     uint64 // ']' or '}'
}

// scanBlockNEON classifies the 64 bytes at p. It always reads 64 bytes and
// writes all of m; p needs no alignment.
//
//go:noescape
func scanBlockNEON(p unsafe.Pointer, m *scanMasks)
