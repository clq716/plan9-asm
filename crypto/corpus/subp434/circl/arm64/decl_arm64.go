package p434

const FpMaxWords = 12

// Fp holds a 448-bit number in its first seven words, least significant first.
type Fp [FpMaxWords]uint64

// subP434 sets z = x-y mod 2p for the SIDH prime p = 2^216 * 3^137 - 1: x-y, plus 2p if
// x < y, truncated to 448 bits. The result is below 2p if x and y are. Only the first seven words of the arrays are read and written.
// z may be x or y.
// The running time does not depend on the values.
//
//go:noescape
func subP434(z, x, y *Fp)
