//go:build !purego && (!goexperiment.simd || go1.27)

package sparse

//go:noescape
func gather64AVX2(dst []uint64, src Uint64Array)
