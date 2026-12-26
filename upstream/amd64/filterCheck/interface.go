//go:build !purego && (!goexperiment.simd || go1.27)

package bloom

//go:noescape
func filterCheck(f []Block, x uint64) bool
