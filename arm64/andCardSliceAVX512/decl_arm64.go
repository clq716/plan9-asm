package roaring

// andCardSliceSVE stores a[i] & b[i] in dst[i] for all i < len(a) and returns the number of
// set bits of the result. Any length is valid, including 0. dst and b must have at
// least len(a) words, this is not checked. dst may overlap a and b if it starts at or
// before them. Any other overlap may give wrong results. The main loop is NEON, the tail
// needs SVE.
//
//go:noescape
func andCardSliceSVE(dst, a, b []uint64) uint64
