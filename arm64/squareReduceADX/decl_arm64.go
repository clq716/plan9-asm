package field4x64

// squareReduce sets r = a*a mod p for the secp256k1 prime p = 2^256 - 0x1000003D1 (four
// 64-bit words, little-endian order). a may be any 256-bit number, the
// result is always below p. r may alias a. The running time does not
// depend on the values.
//
//go:noescape
func squareReduce(r *[4]uint64, a *[4]uint64)
