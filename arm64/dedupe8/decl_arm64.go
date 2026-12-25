package sortedset

// dedupe8 copies the 8-byte items of src to dst without those that equal their
// predecessor in src and returns the number of bytes kept, 0 for an empty src.
//
// len(src) must be a multiple of 8 and len(dst) at least len(src). Neither is checked,
// and with other lengths memory behind the slices may be read and written. dst may be
// src itself or start at least one item before it, also if they overlap. Any other
// overlap may give wrong results. No byte after the result is written.
//
//go:noescape
func dedupe8(dst []byte, src []byte) int
