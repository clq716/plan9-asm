package xor

//go:noescape
func bytesAVX2mini(dst, src0, src1 []byte, size int)
