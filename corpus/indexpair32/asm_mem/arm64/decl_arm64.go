package mem

// indexPair32 returns the byte offset of the first 32-byte item of b that equals the item
// after it, or -1 if there is none. A pair off the 32-byte grid does not count.
// Lengths 0 and 32 give -1. Nothing outside b is read, but len(b) must be a multiple
// of 32: this is not checked, and any other length reads up to 31 bytes behind b. Uses NEON.
//
//go:noescape
func indexPair32(b []byte) int
