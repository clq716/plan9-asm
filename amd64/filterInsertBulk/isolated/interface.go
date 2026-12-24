//go:build !purego && (!goexperiment.simd || go1.27)

package bloom

//go:noescape
func filterInsertBulk(f []Block, x []uint64)
