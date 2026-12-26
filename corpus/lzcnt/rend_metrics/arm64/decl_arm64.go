package metrics

// lzcnt returns the number of leading zero bits of x, 64 for 0.
//
//go:noescape
func lzcnt(x uint64) uint64
