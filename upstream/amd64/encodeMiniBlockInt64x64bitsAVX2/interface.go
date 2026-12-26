//go:build !purego && (!goexperiment.simd || go1.27)

package delta

//go:noescape
func encodeMiniBlockInt64x64bitsAVX2(dst *byte, src *[miniBlockSize]int64)
