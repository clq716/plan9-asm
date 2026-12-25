package s2

//go:noescape
func calcBlockSize(src []byte, tmp *[32768]byte) int
