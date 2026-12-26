//go:build !purego && (!goexperiment.simd || go1.27)

package delta

//go:noescape
func encodeMiniBlockInt32Default(dst *byte, src *[miniBlockSize]int32, bitWidth uint)
