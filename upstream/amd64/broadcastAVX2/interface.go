//go:build !purego && (!goexperiment.simd || go1.27)

package bytealg

//go:noescape
func broadcastAVX2(dst []byte, src byte)
