package hub

// add returns a+b modulo 2^64.
//
//go:noescape
func add(a, b int) int
