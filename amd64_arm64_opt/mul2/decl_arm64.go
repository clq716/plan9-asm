package xts

const blockSize = 16

//go:noescape
func mul2(tweak *[blockSize]byte, isGB bool)
