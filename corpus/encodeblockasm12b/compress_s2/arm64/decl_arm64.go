package s2

//go:noescape
func encodeBlockAsm12B(dst []byte, src []byte, tmp *[16384]byte) int
