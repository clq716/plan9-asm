//go:build !purego && (!goexperiment.simd || go1.27)

package delta

//go:noescape
func blockMinInt64AVX2(block *[blockSize]int64) int64
