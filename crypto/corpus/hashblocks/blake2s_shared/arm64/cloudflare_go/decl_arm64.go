package blake2s

// hashBlocks runs the BLAKE2s compression function over every 64-byte block of
// blocks. Before each block it adds 64 to c, a 64-bit byte counter with the low
// word in c[0]. flag is XORed into v14: 0xffffffff for the final block, 0 for
// all others. The new chaining value and counter are left in h and c.
//
// len(blocks) must be a multiple of 64. The amd64 versions also require at
// least one block; this one returns without touching h and c when there is
// none. h, c and blocks must not overlap and need no particular alignment
// beyond that of their types.
//
//go:noescape
func hashBlocks(h *[8]uint32, c *[2]uint32, flag uint32, blocks []byte)
