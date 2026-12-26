package argon2

// block is the 1024-byte Argon2 block.
type block [128]uint64

// blamkaNEON applies the permutation of the Argon2 compression function
// (RFC 9106, section 3.5) to b in place: first to the 8 rows of 16 consecutive
// words, then to the 8 columns of 2 words from each row.
//
// It reads and writes exactly the 1024 bytes of b, which needs no particular
// alignment, and uses them as scratch space while it runs. The CPU must have
// the SHA3 instructions (XAR).
//
//go:noescape
func blamkaNEON(b *block)
