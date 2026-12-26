package delta

const miniBlockSize = 32

// encodeMiniBlockInt32x2bitsNEON packs the lowest two bits of the 32 values into the 8 bytes
// at dst, first value in the lowest bits. Higher bits are ignored. dst needs no alignment.
//
//go:noescape
func encodeMiniBlockInt32x2bitsNEON(dst *byte, src *[miniBlockSize]int32)
