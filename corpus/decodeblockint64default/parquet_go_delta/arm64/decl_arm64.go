package delta

// decodeBlockInt64Default replaces dst[i] by lastValue plus the sum of
// dst[k]+minDelta over all k <= i, wrapping around, and returns the last sum
// (lastValue when dst is empty). Any length is valid.
//
//go:noescape
func decodeBlockInt64Default(dst []int64, minDelta, lastValue int64) int64
