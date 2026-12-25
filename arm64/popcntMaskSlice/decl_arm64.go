package roaring

// popcntMaskSliceSVE returns the number of set bits of s[i] &^ m[i] summed over
// all i < len(s). Any length is valid, including 0. m must have at least len(s)
// words, this is not checked. The slices may overlap. The main loop is NEON, the
// tail needs SVE.
//
//go:noescape
func popcntMaskSliceSVE(s, m []uint64) uint64
