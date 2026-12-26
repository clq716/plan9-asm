package mem

// indexPair16 returns the byte offset of the first 16-byte item of b that equals the item
// after it, or -1 if there is none. A pair off the 16-byte grid does not count.
// Lengths 0 and 16 give -1. Nothing outside b is read, but len(b) must be a multiple
// of 16: this is not checked, and any other length reads up to 15 bytes behind b. Uses NEON.
//
//go:noescape
func indexPair16(b []byte) int
