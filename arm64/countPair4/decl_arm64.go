package mem

// countPair4 returns the number of 4-byte items of b that equal the item before them.
// Overlapping runs count every adjacent pair. len(b) must be a multiple of 4; it is
// not checked. Lengths 0 and 4 give 0. Nothing outside b is read.
// The main loop is NEON, the tail needs SVE.
//
//go:noescape
func countPair4(b []byte) int
