package s2

//go:noescape
func encodeSnappyBetterBlockAsm(dst []byte, src []byte, tmp *[589824]byte) int
