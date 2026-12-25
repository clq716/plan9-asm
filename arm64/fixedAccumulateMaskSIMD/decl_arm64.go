package vector

// fixedAccumulateMaskSIMD replaces every item of buf by min(|sum|>>2, 0xffff), sum being
// the wrapping int32 sum of all items up to it. |-1<<31| counts as 1<<31. Any length.
//
//go:noescape
func fixedAccumulateMaskSIMD(buf []uint32)
