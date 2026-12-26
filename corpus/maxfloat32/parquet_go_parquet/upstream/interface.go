//go:build !purego && (!goexperiment.simd || go1.27)

package parquet

//go:noescape
func maxFloat32(data []float32) float32
