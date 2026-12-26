//go:build !purego && (!goexperiment.simd || go1.27)

package xxhash

//go:noescape
func MultiSum64Uint32(h []uint64, v []uint32) int
