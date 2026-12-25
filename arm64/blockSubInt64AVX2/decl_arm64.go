package delta

const blockSize = 128

// blockSubInt64NEON subtracts value from every element of block, wrapping
// around. block needs only the natural alignment of int64.
//
//go:noescape
func blockSubInt64NEON(block *[blockSize]int64, value int64)
