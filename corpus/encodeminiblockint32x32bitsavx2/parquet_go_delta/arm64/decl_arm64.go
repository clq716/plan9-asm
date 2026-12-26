package delta

const miniBlockSize = 32

// encodeMiniBlockInt32x32bits copies the 32 values to the 128 bytes at dst. dst needs no
// alignment and may overlap src.
//
//go:noescape
func encodeMiniBlockInt32x32bits(dst *byte, src *[miniBlockSize]int32)
