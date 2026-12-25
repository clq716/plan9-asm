package bls12381

// fe is a field element, six 64-bit limbs, least significant first.
type fe [6]uint64

// lsubAssign sets a = a - b mod 2^384.
// There is no reduction; the borrow out of the top limb is dropped.
// a and b may be the same variable.
//
//go:noescape
func lsubAssign(a, b *fe)
