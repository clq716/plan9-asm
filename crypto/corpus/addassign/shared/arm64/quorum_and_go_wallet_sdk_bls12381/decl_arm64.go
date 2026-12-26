package bls12381

// fe is a field element, six 64-bit limbs, least significant first.
type fe [6]uint64

// addAssign sets a = a + b mod p for the BLS12-381 base field modulus p.
// The 384-bit sum loses its carry and p is subtracted once if the sum is at least p.
// The result is fully reduced if the input is; larger inputs give the same 384 bits as on amd64.
// a and b may be the same variable.
//
//go:noescape
func addAssign(a, b *fe)
