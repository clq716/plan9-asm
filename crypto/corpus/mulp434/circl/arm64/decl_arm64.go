package p434

const FpMaxWords = 12

// Fp holds a 448-bit number in its first seven words, least significant first.
type Fp [FpMaxWords]uint64

// FpX2 holds an 896-bit number in its first 14 words.
type FpX2 [2 * FpMaxWords]uint64

// mulP434 sets z = x*y, the exact product, for any 448-bit x and y. Only the first
// 14 words of z are written and only the first seven of x and y are read.
// x may equal y, z must not overlap x or y.
// The running time does not depend on the values.
//
//go:noescape
func mulP434(z *FpX2, x, y *Fp)
