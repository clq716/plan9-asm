package mem

// countPair8 returns the number of 8-byte items of b that equal the item before them.
// Overlapping runs count every adjacent pair. len(b) must be a multiple of 8; it is
// not checked. Lengths 0 and 8 give 0. Nothing outside b is read.
// The main loop is NEON, the tail needs SVE.
//
//go:noescape
func countPair8(b []byte) int
