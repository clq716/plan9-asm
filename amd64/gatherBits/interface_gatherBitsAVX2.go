//go:build !purego && (!goexperiment.simd || go1.27)

package sparse

//go:noescape
func gatherBitsAVX2(dst []byte, src Uint8Array)
