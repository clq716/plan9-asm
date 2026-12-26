package bls12381

// fe is a field element, six 64-bit limbs, least significant first.
type fe [6]uint64

// ladd sets c = a + b mod 2^384.
// There is no reduction; the carry out of the top limb is dropped.
// c may be the same variable as a or b, and a the same as b.
//
//go:noescape
func ladd(c, a, b *fe)
