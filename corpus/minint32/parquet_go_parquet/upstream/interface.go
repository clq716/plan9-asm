//go:build !purego && (!goexperiment.simd || go1.27)

package parquet

//go:noescape
func minInt32(data []int32) int32
