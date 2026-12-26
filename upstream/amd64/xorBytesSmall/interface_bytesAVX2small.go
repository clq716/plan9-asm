package xor

//go:noescape
func bytesAVX2small(dst, src0, src1 []byte, size int)
