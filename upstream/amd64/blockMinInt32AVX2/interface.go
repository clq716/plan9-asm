//go:build !purego && (!goexperiment.simd || go1.27)

package delta

//go:noescape
func blockMinInt32AVX2(block *[blockSize]int32) int32
