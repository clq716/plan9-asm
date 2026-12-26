package roaring

// fillLeastSignificant16bitsVectorUnchecked stores mask + 64*i + bit, modulo 2^32, for every
// set bit of bitmap[i] in ascending order from x[pos] on and returns pos plus the
// number of values. Nothing else is written. The caller guarantees
// len(x)-pos >= 64*len(bitmap) and pos >= 0, this is not checked. Any length of
// bitmap is valid, including 0. x must not overlap bitmap. It needs a CPU
// with SVE.
//
//go:noescape
func fillLeastSignificant16bitsVectorUnchecked(bitmap []uint64, x []uint32, pos int, mask uint32) int
