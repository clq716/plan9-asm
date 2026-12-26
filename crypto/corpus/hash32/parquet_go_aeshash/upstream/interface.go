//go:build !purego && (!goexperiment.simd || go1.27)

package aeshash

//go:noescape
func Hash32(value uint32, seed uintptr) uintptr
