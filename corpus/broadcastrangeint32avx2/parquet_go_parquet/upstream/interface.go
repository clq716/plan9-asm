//go:build !purego && (!goexperiment.simd || go1.27)

package parquet

//go:noescape
func broadcastRangeInt32AVX2(dst []int32, base int32)
