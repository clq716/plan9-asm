package p434

const FpMaxWords = 12

// Fp holds a 448-bit number in its first seven words, least significant first.
type Fp [FpMaxWords]uint64

// addP434 sets z = x+y mod 2p for the SIDH prime p = 2^216 * 3^137 - 1: s = x+y mod 2^448,
// minus 2p if s >= 2p. The result is below 2p if x and y are. Only the first seven words of the arrays are read and written.
// z may be x or y.
// The running time does not depend on the values.
//
//go:noescape
func addP434(z, x, y *Fp)
