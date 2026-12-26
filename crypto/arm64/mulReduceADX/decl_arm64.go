package field4x64

// mulReduce sets r = a*b mod p for the secp256k1 prime p = 2^256 - 0x1000003D1 (four
// 64-bit words, little-endian order). a and b may be any 256-bit number, the
// result is always below p. r may alias a and b. The running time does not
// depend on the values.
//
//go:noescape
func mulReduce(r *[4]uint64, a, b *[4]uint64)
