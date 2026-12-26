package bls12381

// fe is a field element, six 64-bit limbs, least significant first.
type fe [6]uint64

// subAssign sets a = a - b mod p for the BLS12-381 base field modulus p.
// p is added once if the subtraction borrows.
// The result is fully reduced if the input is; larger inputs give the same 384 bits as on amd64.
// a and b may be the same variable.
//
//go:noescape
func subAssign(a, b *fe)
