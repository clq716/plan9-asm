package vector

// fixedAccumulateOpSrcSIMD stores the high byte of the coverage m (0..0xffff) for every
// item of src to dst. m = min(|sum|>>2, 0xffff), sum being the wrapping int32 sum of
// all items up to it; |-1<<31| counts as 1<<31. Any length; nothing is written if
// len(dst) < len(src). dst may overlap src if it starts at or before it. Any other
// overlap may give wrong results.
//
//go:noescape
func fixedAccumulateOpSrcSIMD(dst []uint8, src []uint32)
