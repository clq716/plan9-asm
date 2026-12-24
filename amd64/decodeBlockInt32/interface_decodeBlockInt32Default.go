//go:build !purego && (!goexperiment.simd || go1.27)

package delta

//go:noescape
func decodeBlockInt32Default(dst []int32, minDelta, lastValue int32) int32
