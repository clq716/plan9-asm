//go:build !purego && (!goexperiment.simd || go1.27)

package parquet

//go:noescape
func dictionaryBoundsFloat32(dict []float32, indexes []int32) (min, max float32, err errno)
