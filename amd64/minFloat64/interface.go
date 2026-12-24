//go:build !purego && (!goexperiment.simd || go1.27)

package parquet

//go:noescape
func minFloat64(data []float64) float64
