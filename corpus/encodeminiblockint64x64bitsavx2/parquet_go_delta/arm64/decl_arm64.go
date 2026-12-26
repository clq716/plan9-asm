package delta

const miniBlockSize = 32

// encodeMiniBlockInt64x64bits copies the 32 values to the 256 bytes at dst. dst needs no
// alignment and may overlap src.
//
//go:noescape
func encodeMiniBlockInt64x64bits(dst *byte, src *[miniBlockSize]int64)
