//go:build !purego && (!goexperiment.simd || go1.27)

package bloom

//go:noescape
func filterInsert(f []Block, x uint64)
