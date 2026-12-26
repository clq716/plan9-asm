//go:build !purego && (!goexperiment.simd || go1.27)

package parquet

//go:noescape
func combinedBoundsFloat64(data []float64) (min, max float64)
