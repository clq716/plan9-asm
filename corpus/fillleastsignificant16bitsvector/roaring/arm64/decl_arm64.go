package roaring

// fillLeastSignificant16bitsVector stores mask + 64*i + bit, modulo 2^32, for every
// set bit of bitmap[i] in ascending order from x[pos] on and returns pos plus the
// number of values. If the values of a word do not fit into x it returns -1; the
// values of the words before it are stored then. Nothing else is written. pos must
// not be negative; if it is beyond len(x), the result is -1 unless all words are
// zero. Any length of bitmap is valid, including 0. x must not overlap
// bitmap. It needs a CPU with SVE.
//
//go:noescape
func fillLeastSignificant16bitsVector(bitmap []uint64, x []uint32, pos int, mask uint32) int
