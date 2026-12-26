package instr

// Sum2 returns the sum of the elements of s modulo 2^64, 0 for an empty slice.
// It needs SVE.
//
//go:noescape
func Sum2(s []int64) int64
