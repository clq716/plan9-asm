//go:build amd64

package base58

//go:noescape
func decodeMatMul32(intermediate *[intermediateSz32]uint64, bin *[binarySz32]uint64)
