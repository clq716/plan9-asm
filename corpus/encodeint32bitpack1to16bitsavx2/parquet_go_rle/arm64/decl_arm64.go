package rle

// encodeInt32Bitpack1to16bitsNEON packs the low bitWidth bits of every value, first
// value in the lowest bits, and returns the size of the result, len(src)*bitWidth.
// bitWidth is 1..16; higher bits of the values are ignored. Each group is written as 16
// bytes: dst needs (len(src)-1)*bitWidth+16 bytes, those after the result are cleared.
// dst may overlap src if it starts at or before it. Any other overlap may give wrong
// results. src may be empty.
//
//go:noescape
func encodeInt32Bitpack1to16bitsNEON(dst []byte, src [][8]int32, bitWidth uint) int
