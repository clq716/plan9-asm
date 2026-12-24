//go:build !purego && (!goexperiment.simd || go1.27)

package bytestreamsplit

//go:noescape
func encodeDouble(dst, src []byte)
