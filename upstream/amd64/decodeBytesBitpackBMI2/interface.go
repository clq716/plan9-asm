//go:build !purego && (!goexperiment.simd || go1.27)

package rle

//go:noescape
func decodeBytesBitpackBMI2(dst, src []byte, count, bitWidth uint)
