package sum

// Sum returns a+b modulo 2^64.
//
//go:noescape
func Sum(a, b int) int
