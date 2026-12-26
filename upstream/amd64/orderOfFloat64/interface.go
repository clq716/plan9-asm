//go:build !purego && (!goexperiment.simd || go1.27)

package parquet

//go:noescape
func orderOfFloat64(data []float64) int
