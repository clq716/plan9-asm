//go:build !purego && (!goexperiment.simd || go1.27)

package delta

//go:noescape
func blockDeltaInt32AVX2(block *[blockSize]int32, lastValue int32) int32
