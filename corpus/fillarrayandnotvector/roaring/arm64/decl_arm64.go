package roaring

// fillArrayANDNOTVector stores the positions of the set bits of bitmap1[i] &^ bitmap2[i],
// 64*i+bit modulo 65536, in ascending order at the start of container and returns
// true. If the values of a word do not fit into the rest of container it returns
// false; the values of the words before it are stored then. Nothing else is
// written. Any length is valid, including 0. bitmap2 must have at least
// len(bitmap1) words, this is not checked. container must not overlap the
// bitmaps. It needs a CPU with SVE.
//
//go:noescape
func fillArrayANDNOTVector(container []uint16, bitmap1, bitmap2 []uint64) bool
