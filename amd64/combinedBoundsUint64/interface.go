//go:build !purego && (!goexperiment.simd || go1.27)

package parquet

//go:noescape
func combinedBoundsUint64(data []uint64) (min, max uint64)
