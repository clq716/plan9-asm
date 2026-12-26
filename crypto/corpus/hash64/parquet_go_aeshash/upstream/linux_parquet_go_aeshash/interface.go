//go:build !purego && (!goexperiment.simd || go1.27)

package aeshash

//go:noescape
func Hash64(value uint64, seed uintptr) uintptr
