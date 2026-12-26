//go:build !purego && (!goexperiment.simd || go1.27)

package parquet

//go:noescape
func dictionaryBoundsInt64(dict []int64, indexes []int32) (min, max int64, err errno)
