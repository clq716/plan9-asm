package s2

//go:noescape
func encodeBetterBlockAsm8B(dst []byte, src []byte, tmp *[5120]byte) int
