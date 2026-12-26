//go:build !purego && (!goexperiment.simd || go1.27)

package parquet

//go:noescape
func dictionaryBoundsUint64(dict []uint64, indexes []int32) (min, max uint64, err errno)
