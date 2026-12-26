//go:build !purego && (!goexperiment.simd || go1.27)

package parquet

//go:noescape
func combinedBoundsInt64AVX512(data []int64) (min, max int64)
