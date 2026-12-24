//go:build !purego && (!goexperiment.simd || go1.27)

package delta

//go:noescape
func decodeBlockInt64Default(dst []int64, minDelta, lastValue int64) int64
