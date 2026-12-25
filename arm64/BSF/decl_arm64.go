package instr

// BSF returns the index of the least significant set bit of n, or -1 for 0.
//
//go:noescape
func BSF(n int64) int
