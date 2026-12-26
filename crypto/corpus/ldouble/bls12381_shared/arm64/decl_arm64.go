package bls12381

// fe is a field element, six 64-bit limbs, least significant first.
type fe [6]uint64

// ldouble sets c = 2a mod 2^384.
// There is no reduction; the bit shifted out of the top limb is dropped.
// c may be the same variable as a.
//
//go:noescape
func ldouble(c, a *fe)
