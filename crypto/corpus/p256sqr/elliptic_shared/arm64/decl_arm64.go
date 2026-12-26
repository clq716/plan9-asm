package elliptic

// p256Sqr sets res = in*in*2^-256 mod p for the P-256 prime
// p = 2^256 - 2^224 + 2^192 + 2^96 - 1 (Montgomery squaring, four 64-bit
// words, little-endian order). Each slice must hold at least four words, the
// lengths are not checked. The result is below p if in is below p; larger
// operands give the same bytes as the amd64 version. res may alias in. The
// running time does not depend on the values.
//
//go:noescape
func p256Sqr(res, in []uint64)
