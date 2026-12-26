package argon2

// block is the 1024-byte Argon2 block.
type block [128]uint64

// mixBlocksNEON sets out[i] = a[i] ^ b[i] ^ c[i] for all 128 words. out may be the
// same block as any of the inputs; other overlaps are not allowed.
//
//go:noescape
func mixBlocksNEON(out, a, b, c *block)
