package xxhash

// Digest starts with the four XXH64 accumulators.
type Digest struct{ v1, v2, v3, v4 uint64 }

// writeBlocks runs the XXH64 round over every complete 32-byte block of b,
// updates the four accumulators of d in place and returns the number of bytes
// consumed, len(b) rounded down to a multiple of 32.
//
// len(b) must be at least 32, as in the original; the up to 31 bytes behind the
// last block are not read. No alignment is required. d must not overlap b.
//
//go:noescape
func writeBlocks(d *Digest, b []byte) int
