package sortedset

// dedupe1 copies the byte items of src to dst without those that equal their
// predecessor in src and returns the number of bytes kept, 0 for an empty src.
//
// len(dst) must be at least len(src). dst may overlap src if it starts at or before it.
// Any other overlap may give wrong results. The bytes of dst between the result and
// len(src) are unspecified. It needs a CPU with SVE.
//
//go:noescape
func dedupe1(dst []byte, src []byte) int
