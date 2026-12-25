package rle

// encodeBytesBitpackNEON packs the low bitWidth bits of every byte of src, first byte
// in the lowest bits, and returns the size of the result, len(src)*bitWidth. bitWidth
// is 1..8; higher bits of the bytes are ignored. Each word is written as 8 bytes: dst
// needs (len(src)-1)*bitWidth+8 bytes, those after the result are cleared. dst may
// overlap src if it starts at or before it. Any other overlap may give wrong results.
// src may be empty.
//
//go:noescape
func encodeBytesBitpackNEON(dst []byte, src []uint64, bitWidth uint) int
