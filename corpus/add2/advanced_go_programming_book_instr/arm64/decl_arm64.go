package instr

// Add2 returns n+m modulo 2^64.
//
//go:noescape
func Add2(n, m int64) int64
