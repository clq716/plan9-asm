//go:build !purego && (!goexperiment.simd || go1.27)

package rle

//go:noescape
func encodeInt32IndexEqual8ContiguousAVX2(words [][8]int32) int
