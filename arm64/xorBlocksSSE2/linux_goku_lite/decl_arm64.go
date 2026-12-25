package argon2

// block is the 1024-byte Argon2 block.
type block [128]uint64

// xorBlocksNEON computes out[i] ^= a[i] ^ b[i] ^ c[i] for all 128 words. out may be the
// same block as any of the inputs; other overlaps are not allowed.
//
//go:noescape
func xorBlocksNEON(out, a, b, c *block)
