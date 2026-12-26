//go:build !purego && (!goexperiment.simd || go1.27)

package delta

//go:noescape
func encodeMiniBlockInt32x32bitsAVX2(dst *byte, src *[miniBlockSize]int32)
