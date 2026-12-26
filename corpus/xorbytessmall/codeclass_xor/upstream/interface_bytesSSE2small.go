package xor

//go:noescape
func bytesSSE2small(dst, src0, src1 []byte, size int)
