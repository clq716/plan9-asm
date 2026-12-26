//go:build !purego && (!goexperiment.simd || go1.27)

package parquet

//go:noescape
func minInt64(data []int64) int64
