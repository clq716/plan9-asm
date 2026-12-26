//go:build !purego && (!goexperiment.simd || go1.27)

package delta

//go:noescape
func blockDeltaInt64AVX2(block *[blockSize]int64, lastValue int64) int64
