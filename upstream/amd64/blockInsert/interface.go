//go:build !purego && (!goexperiment.simd || go1.27)

package bloom

//go:noescape
func blockInsert(b *Block, x uint32)
