package roaring

// fillArraySkipVector stores the positions of the set bits of bitmap,
// 64*i+bit modulo 65536, in ascending order at the start of container and returns
// true. If the values of a word do not fit into the rest of container it returns
// false; the values of the words before it are stored then. Nothing else is
// written. Any length is valid, including 0, but like in the original the
// last len(bitmap)%8 words are ignored. container must not overlap bitmap.
// It needs a CPU with SVE.
//
//go:noescape
func fillArraySkipVector(bitmap []uint64, container []uint16) bool
