//go:build !purego && (!goexperiment.simd || go1.27)

package parquet

//go:noescape
func maxUint32(data []uint32) uint32
