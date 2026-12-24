//go:build !purego && (!goexperiment.simd || go1.27)

package parquet

//go:noescape
func combinedBoundsUint32(data []uint32) (min, max uint32)
