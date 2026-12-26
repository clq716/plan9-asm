//go:build !purego && (!goexperiment.simd || go1.27)

package sparse

//go:noescape
func gatherBitsDefault(dst []byte, src Uint8Array)
