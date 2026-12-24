//go:build !purego && (!goexperiment.simd || go1.27)

package xxhash

//go:noescape
func MultiSum64Uint128(h []uint64, v [][16]byte) int
