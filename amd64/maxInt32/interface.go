//go:build !purego && (!goexperiment.simd || go1.27)

package parquet

//go:noescape
func maxInt32(data []int32) int32
