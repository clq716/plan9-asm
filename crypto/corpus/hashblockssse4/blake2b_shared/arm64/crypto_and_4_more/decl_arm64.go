package blake2b

// hashBlocks runs the BLAKE2b compression function over every 128-byte block of
// blocks. Before each block it adds 128 to c, a 128-bit byte counter with the
// low word in c[0]. flag is XORed into v14: all ones for the final block, 0 for
// all others. The new chaining value and counter are left in h and c.
//
// len(blocks) must be a multiple of 128. The amd64 version also requires at
// least one block; this one returns without touching h and c when there is
// none. h, c and blocks must not overlap and need no particular alignment
// beyond that of their types.
//
//go:noescape
func hashBlocks(h *[8]uint64, c *[2]uint64, flag uint64, blocks []byte)
