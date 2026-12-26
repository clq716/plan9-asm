//go:build !purego && (!goexperiment.simd || go1.27)

package sparse

//go:noescape
func gather32AVX2(dst []uint32, src Uint32Array)
