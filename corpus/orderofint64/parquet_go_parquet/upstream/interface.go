//go:build !purego && (!goexperiment.simd || go1.27)

package parquet

//go:noescape
func orderOfInt64(data []int64) int
