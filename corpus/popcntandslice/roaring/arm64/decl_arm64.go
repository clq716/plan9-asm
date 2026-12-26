package roaring

// popcntAndSliceSVE returns the number of set bits of s[i] & m[i] summed over
// all i < len(s). Any length is valid, including 0. m must have at least len(s)
// words, this is not checked. The slices may overlap. The main loop is NEON, the
// tail needs SVE.
//
//go:noescape
func popcntAndSliceSVE(s, m []uint64) uint64
