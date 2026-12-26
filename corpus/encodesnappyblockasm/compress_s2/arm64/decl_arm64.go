package s2

//go:noescape
func encodeSnappyBlockAsm(dst []byte, src []byte, tmp *[65536]byte) int
