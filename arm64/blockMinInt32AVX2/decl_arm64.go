package delta

const blockSize = 128

// blockMinInt32NEON returns the smallest value of the block.
//
//go:noescape
func blockMinInt32NEON(block *[blockSize]int32) int32
