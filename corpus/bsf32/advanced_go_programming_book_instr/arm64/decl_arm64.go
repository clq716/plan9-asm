package instr

// BSF32 returns the index of the least significant set bit of n, or -1 for 0.
//
//go:noescape
func BSF32(n int32) int32
