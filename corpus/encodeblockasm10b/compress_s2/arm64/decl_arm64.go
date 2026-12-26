package s2

//go:noescape
func encodeBlockAsm10B(dst []byte, src []byte, tmp *[4096]byte) int
