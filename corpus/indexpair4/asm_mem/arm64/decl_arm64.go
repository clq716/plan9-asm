package mem

// indexPair4 returns the byte offset of the first 4-byte item of b that equals the item
// after it, or -1 if there is none. A pair off the 4-byte grid does not count.
// Lengths 0 and 4 give -1. Nothing outside b is read, but len(b) must be a multiple
// of 4: this is not checked, and any other length reads up to 3 bytes behind b. Needs SVE.
//
//go:noescape
func indexPair4(b []byte) int
