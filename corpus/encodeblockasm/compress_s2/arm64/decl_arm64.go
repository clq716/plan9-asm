package s2

//go:noescape
func encodeBlockAsm(dst []byte, src []byte, tmp *[65536]byte) int
