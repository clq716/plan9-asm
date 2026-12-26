package delta

const miniBlockSize = 32

// encodeMiniBlockInt32x1bitNEON packs the lowest bit of the 32 values into the 4 bytes
// at dst, first value in the lowest bits. Higher bits are ignored. dst needs no alignment.
//
//go:noescape
func encodeMiniBlockInt32x1bitNEON(dst *byte, src *[miniBlockSize]int32)
