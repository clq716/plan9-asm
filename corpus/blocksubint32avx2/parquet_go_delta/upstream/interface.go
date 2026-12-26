//go:build !purego && (!goexperiment.simd || go1.27)

package delta

//go:noescape
func blockSubInt32AVX2(block *[blockSize]int32, value int32)
