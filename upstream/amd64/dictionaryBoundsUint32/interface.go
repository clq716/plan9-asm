//go:build !purego && (!goexperiment.simd || go1.27)

package parquet

//go:noescape
func dictionaryBoundsUint32(dict []uint32, indexes []int32) (min, max uint32, err errno)
