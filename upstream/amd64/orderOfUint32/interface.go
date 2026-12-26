//go:build !purego && (!goexperiment.simd || go1.27)

package parquet

//go:noescape
func orderOfUint32(data []uint32) int
