//go:build !purego && (!goexperiment.simd || go1.27)

package bloom

//go:noescape
func blockCheck(b *Block, x uint32) bool
