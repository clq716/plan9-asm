package mem

// indexPair1 returns the byte offset of the first 1-byte item of b that equals the item
// after it, or -1 if there is none. Any length is valid.
// Lengths 0 and 1 give -1. Nothing outside b is read. Needs SVE.
//
//go:noescape
func indexPair1(b []byte) int
