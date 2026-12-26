package xts

const blockSize = 16

//go:noescape
func doubleTweaks(tweak *[blockSize]byte, tweaks []byte, isGB bool)
