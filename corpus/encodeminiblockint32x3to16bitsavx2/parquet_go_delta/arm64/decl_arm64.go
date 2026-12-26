package delta

const miniBlockSize = 32

// encodeMiniBlockInt32x3to16bitsNEON packs the low bitWidth bits of the 32 values, first
// value in the lowest bits, into the 4*bitWidth bytes at dst. bitWidth is 3..16; higher
// bits of the values are ignored. The bytes from there up to dst+3*bitWidth+16 are
// cleared, so dst needs that much room. dst must not overlap src.
//
//go:noescape
func encodeMiniBlockInt32x3to16bitsNEON(dst *byte, src *[miniBlockSize]int32, bitWidth uint)
