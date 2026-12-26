//go:build !purego && (!goexperiment.simd || go1.27)

package delta

//go:noescape
func decodeByteArrayAVX2x128bits(dst, src []byte, prefix, suffix []int32) int
