package mem

// countPair1 returns the number of i with b[i] == b[i+1]. Overlapping runs count
// every adjacent pair. Any length is valid; lengths 0 and 1 give 0.
// The main loop is NEON, the tail needs SVE.
//
//go:noescape
func countPair1(b []byte) int
