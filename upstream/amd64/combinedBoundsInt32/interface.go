//go:build !purego && (!goexperiment.simd || go1.27)

package parquet

//go:noescape
func combinedBoundsInt32(data []int32) (min, max int32)
