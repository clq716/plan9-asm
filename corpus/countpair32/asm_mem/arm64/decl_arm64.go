package mem

// countPair32 returns the number of 32-byte items of b that equal the item before them.
// Overlapping runs count every adjacent pair. len(b) must be a multiple of 32; it is
// not checked. Lengths 0 and 32 give 0. Nothing outside b is read.
// Uses NEON.
//
//go:noescape
func countPair32(b []byte) int
