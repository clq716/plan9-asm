package sortedset

// dedupe2 copies the 2-byte items of src to dst without those that equal their
// predecessor in src and returns the number of bytes kept, 0 for an empty src.
//
// len(src) must be a multiple of 2 and len(dst) at least len(src). Neither is checked,
// and with other lengths memory behind the slices may be read and written. dst may be
// src itself or start at least one item before it, also if they overlap. Any other
// overlap may give wrong results. The bytes of dst between the result and len(src) are
// unspecified. It needs a CPU with SVE.
//
//go:noescape
func dedupe2(dst []byte, src []byte) int
