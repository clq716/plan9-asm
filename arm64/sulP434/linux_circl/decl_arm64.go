package p434

const FpMaxWords = 12

// FpX2 holds an 896-bit number in its first 14 words.
type FpX2 [2 * FpMaxWords]uint64

// sulP434 sets z = x-y, plus p*2^448 if x < y, truncated to 896 bits, for the SIDH prime
// p = 2^216 * 3^137 - 1. Only the first 14 words of the arrays are read and written.
// z may be x or y, any other overlap is not allowed.
// The running time does not depend on the values.
//
//go:noescape
func sulP434(z, x, y *FpX2)
