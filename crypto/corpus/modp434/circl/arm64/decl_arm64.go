package p434

const FpMaxWords = 12

// Fp holds a 448-bit number in its first seven words, least significant first.
type Fp [FpMaxWords]uint64

// modP434 subtracts p = 2^216 * 3^137 - 1 from x if x >= p, once. The result is below p
// if x is below 2p. Only the first seven words of x are read and written.
// The running time does not depend on the values.
//
//go:noescape
func modP434(x *Fp)
