//go:build !purego && (!goexperiment.simd || go1.27)

package delta

//go:noescape
func encodeByteArraySuffixesAVX2(dst, src []byte, prefix, suffix []int32) (i, j, k int)
