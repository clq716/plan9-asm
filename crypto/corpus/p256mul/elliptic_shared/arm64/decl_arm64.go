package elliptic

// p256Mul sets res = in1*in2*2^-256 mod p for the P-256 prime
// p = 2^256 - 2^224 + 2^192 + 2^96 - 1 (Montgomery multiplication, four
// 64-bit words, little-endian order). Each slice must hold at least four
// words, the lengths are not checked. The result is below p if in1*in2 is
// below p*2^256; other operands give the same bytes as the amd64 version.
// res may alias in1 and in2. The running time does not depend on the values.
//
//go:noescape
func p256Mul(res, in1, in2 []uint64)
