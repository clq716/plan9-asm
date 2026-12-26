package delta

const miniBlockSize = 32

// encodeMiniBlockInt32Default ORs the 32 values, bitWidth bits each, first value in the lowest
// bits, into the 4*bitWidth bytes at dst, which the caller normally clears before.
// bitWidth is 0..32 and every value must be below 1<<bitWidth. Only those bytes are
// read and written. dst needs no alignment and must not overlap src.
//
//go:noescape
func encodeMiniBlockInt32Default(dst *byte, src *[miniBlockSize]int32, bitWidth uint)
