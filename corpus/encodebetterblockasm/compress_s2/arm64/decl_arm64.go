package s2

//go:noescape
func encodeBetterBlockAsm(dst []byte, src []byte, tmp *[589824]byte) int
