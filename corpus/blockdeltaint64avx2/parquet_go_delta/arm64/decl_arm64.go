package delta

const blockSize = 128

// blockDeltaInt64NEON replaces every element of block by its difference to the
// preceding original element, block[i] - block[i-1], where lastValue precedes
// block[0]. Differences wrap around. It returns the original block[127].
// block needs only the natural alignment of int64.
//
//go:noescape
func blockDeltaInt64NEON(block *[blockSize]int64, lastValue int64) int64
