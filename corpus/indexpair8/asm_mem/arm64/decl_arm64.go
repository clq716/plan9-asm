package mem

// indexPair8 returns the byte offset of the first 8-byte item of b that equals the item
// after it, or -1 if there is none. A pair off the 8-byte grid does not count.
// Lengths 0 and 8 give -1. Nothing outside b is read, but len(b) must be a multiple
// of 8: this is not checked, and any other length reads up to 7 bytes behind b. Needs SVE.
//
//go:noescape
func indexPair8(b []byte) int
