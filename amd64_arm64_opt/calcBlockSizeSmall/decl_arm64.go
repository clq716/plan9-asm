package s2

//go:noescape
func calcBlockSizeSmall(src []byte, tmp *[2048]byte) int
