//go:build arm64

package base58

//go:noescape
func encodeMatMul32(src *[32]byte, intermediate *[intermediateSz32]uint64)
