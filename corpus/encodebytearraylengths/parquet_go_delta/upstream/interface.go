//go:build !purego && (!goexperiment.simd || go1.27)

package delta

//go:noescape
func encodeByteArrayLengths(lengths []int32, offsets []uint32)
