package common

// mulHatNEON multiplies two polynomials of circl's Kyber in the domain of nttNEON
// (Poly.MulHat), divided by 2^16, modulo q = 3329. All operands are in the "tangled"
// order of nttNEON and tangleNEON. The results are not reduced: with |a[i] b[i]| up to
// 2^15 q they are at most 2q in absolute value, and exactly the representatives that
// the portable version computes. This also holds for larger inputs, where sums wrap
// modulo 2^16, except that a product of -32768 and -32768 makes the result differ by one
// from amd64. p may be equal to a, b or both; other overlaps are not allowed.
//
//go:noescape
func mulHatNEON(p *[256]int16, a *[256]int16, b *[256]int16)
