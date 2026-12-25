package delta

const blockSize = 128

// blockSubInt32NEON subtracts value from every element of block, wrapping
// around. block needs only the natural alignment of int32.
//
//go:noescape
func blockSubInt32NEON(block *[blockSize]int32, value int32)
