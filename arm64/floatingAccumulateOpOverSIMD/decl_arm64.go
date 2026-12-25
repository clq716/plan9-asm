package vector

// floatingAccumulateOpOverSIMD stores uint8((dst[i]*0x101*(0xffff-m)/0xffff + m) >> 8),
// m being the coverage 0..0xffff, for every item of src to dst. m = trunc(min(|sum|, 1)
// * 65535.996), sum being the float32 sum of all items up to it. NaN counts as 1. Whole
// groups of four are added as (s2+s3)+(s0+s1) before the sum so far, the last one to
// three items one by one. Any length; nothing is written if len(dst) < len(src). dst
// may overlap src if it starts at or before it. Any other overlap may give wrong
// results.
//
//go:noescape
func floatingAccumulateOpOverSIMD(dst []uint8, src []float32)
