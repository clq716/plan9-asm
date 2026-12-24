//go:build !purego && (!goexperiment.simd || go1.27)

package rle

//go:noescape
func encodeInt32Bitpack1to16bitsAVX2(dst []byte, src [][8]int32, bitWidth uint) int
