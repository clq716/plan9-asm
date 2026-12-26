package slice

// AsmSumInt16Slice returns the sum of the elements of v modulo 2^16, 0 for an empty slice.
// It needs SVE.
//
//go:noescape
func AsmSumInt16Slice(v []int16) int16
