//go:build !purego && (!goexperiment.simd || go1.27)

package parquet

//go:noescape
func orderOfFloat32(data []float32) int
