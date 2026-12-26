package mem

// countPair16 returns the number of 16-byte items of b that equal the item before them.
// Overlapping runs count every adjacent pair. len(b) must be a multiple of 16; it is
// not checked. Lengths 0 and 16 give 0. Nothing outside b is read.
// Uses NEON.
//
//go:noescape
func countPair16(b []byte) int
