//go:build !purego && (!goexperiment.simd || go1.27)

package parquet

//go:noescape
func orderOfUint64(data []uint64) int
