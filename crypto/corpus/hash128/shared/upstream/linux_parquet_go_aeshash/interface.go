//go:build !purego && (!goexperiment.simd || go1.27)

package aeshash

//go:noescape
func Hash128(value [16]byte, seed uintptr) uintptr
