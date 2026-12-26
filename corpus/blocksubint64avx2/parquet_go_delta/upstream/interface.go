//go:build !purego && (!goexperiment.simd || go1.27)

package delta

//go:noescape
func blockSubInt64AVX2(block *[blockSize]int64, value int64)
