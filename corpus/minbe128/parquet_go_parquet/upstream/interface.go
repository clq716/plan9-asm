//go:build !purego && (!goexperiment.simd || go1.27)

package parquet

//go:noescape
func minBE128(data [][16]byte) []byte
