package bls12381

// fe is a field element, six words, least significant first.
type fe [6]uint64

// The assembly reads the modulus p and inp = -1/p mod 2^64 from these variables. Nothing
// in the code depends on their values, but only this modulus has been tested.
var modulus = fe{
	0xb9feffffffffaaab, 0x1eabfffeb153ffff, 0x6730d2a0f6b0f624,
	0x64774b84f38512bf, 0x4b1ba7b6434bacd7, 0x1a0111ea397fe69a,
}

var inp uint64 = 0x89f3fffcfffcfffd

// mul sets c = a*b*2^-384 mod p (Montgomery multiplication): t = (a*b + m*p)/2^384 with
// 0 <= m < 2^384, minus p if t >= p. The result is below p if a*b < p*2^384, for example
// for operands below 2p. a may be any 384-bit value, as in the Go version of the project.
// b must be below 2^384-p (about 8.8p); above that a carry can be lost and c is then not
// congruent to the product.
// c may alias a and b.
// The running time does not depend on the values.
//
//go:noescape
func mul(c, a, b *fe)
