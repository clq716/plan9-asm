package xxhash

// xxh starts with the four XXH64 accumulators.
type xxh struct{ v1, v2, v3, v4 uint64 }

// writeBlocks runs the XXH64 round over every complete 32-byte block of b,
// updates the four accumulators of x in place and returns the unprocessed rest
// of b, a slice of len(b)%32 bytes with cap equal to len. An empty rest keeps
// the base pointer of b.
//
// len(b) must be at least 32, as in the original; the bytes of the rest are not
// read. No alignment is required. x must not overlap b.
//
// The declaration must not be marked go:noescape: the result points into b.
func writeBlocks(x *xxh, b []byte) []byte
