package delta

const blockSize = 128

// blockMinInt64SVE returns the smallest value of the block. It needs a CPU
// with SVE.
//
//go:noescape
func blockMinInt64SVE(block *[blockSize]int64) int64
