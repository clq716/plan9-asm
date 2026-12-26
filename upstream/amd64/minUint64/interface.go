//go:build !purego && (!goexperiment.simd || go1.27)

package parquet

//go:noescape
func minUint64(data []uint64) uint64
