//go:build !purego && (!goexperiment.simd || go1.27)

package parquet

//go:noescape
func combinedBoundsFloat32(data []float32) (min, max float32)
