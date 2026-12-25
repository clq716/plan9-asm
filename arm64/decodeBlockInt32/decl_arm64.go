package delta

// decodeBlockInt32NEON replaces dst[i] by lastValue plus the sum of
// dst[k]+minDelta over all k <= i, wrapping around, and returns the last sum
// (lastValue when dst is empty). Any length is valid.
//
//go:noescape
func decodeBlockInt32NEON(dst []int32, minDelta, lastValue int32) int32
