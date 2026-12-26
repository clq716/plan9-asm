package delta

const miniBlockSize = 32

// encodeMiniBlockInt64Default ORs the 32 values, bitWidth bits each, first value in the lowest
// bits, into the 4*bitWidth bytes at dst, which the caller normally clears before.
// bitWidth is 0..64 and every value must be below 1<<bitWidth. Only those bytes are
// read and written. dst needs no alignment and must not overlap src.
//
//go:noescape
func encodeMiniBlockInt64Default(dst *byte, src *[miniBlockSize]int64, bitWidth uint)
