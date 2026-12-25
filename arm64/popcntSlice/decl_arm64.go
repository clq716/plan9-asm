package roaring

// popcntSliceSVE returns the number of set bits of all words of s. Any length
// is valid, including 0. The main loop is NEON, the tail needs SVE.
//
//go:noescape
func popcntSliceSVE(s []uint64) uint64
