//go:build !purego && (!goexperiment.simd || go1.27)

package delta

//go:noescape
func decodeByteArrayOffsets(offsets []uint32, prefix, suffix []int32)
