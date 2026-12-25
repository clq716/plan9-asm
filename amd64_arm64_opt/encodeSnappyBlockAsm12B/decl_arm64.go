package s2

//go:noescape
func encodeSnappyBlockAsm12B(dst []byte, src []byte, tmp *[16384]byte) int
