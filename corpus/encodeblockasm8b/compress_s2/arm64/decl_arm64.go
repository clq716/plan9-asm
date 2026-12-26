package s2

//go:noescape
func encodeBlockAsm8B(dst []byte, src []byte, tmp *[1024]byte) int
