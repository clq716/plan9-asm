package s2

//go:noescape
func encodeBetterBlockAsm10B(dst []byte, src []byte, tmp *[20480]byte) int
