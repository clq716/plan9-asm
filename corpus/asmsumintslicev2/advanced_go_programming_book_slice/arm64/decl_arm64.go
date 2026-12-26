package slice

// AsmSumIntSliceV2 returns the sum of the elements of s modulo 2^64, 0 for an empty slice.
// It needs SVE.
//
//go:noescape
func AsmSumIntSliceV2(s []int) int
