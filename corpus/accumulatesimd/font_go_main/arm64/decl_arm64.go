package sample

// accumulateSIMD stores the high byte of the coverage m (0..0xffff) for every item of
// src to dst. m = trunc(min(|sum|, 1) * 255.99998) << 8, sum being the float32 sum of
// all items up to it. NaN counts as 1. Whole groups of four are added as
// (s2+s3)+(s0+s1) before the sum so far, the last one to three items one by one. All
// additions round toward zero; the rounding mode of the caller is restored. Any length;
// nothing is written if len(dst) < len(src). dst may overlap src if it starts at or
// before it. Any other overlap may give wrong results.
//
//go:noescape
func accumulateSIMD(dst []uint8, src []float32)
