package bls12377

// fe is a field element, six 64-bit limbs, least significant first.
type fe [6]uint64

// sub sets c = a - b mod p for the BLS12-377 base field modulus p.
// p is added once if the subtraction borrows.
// The result is fully reduced if the input is; larger inputs give the same 384 bits as on amd64.
// c may be the same variable as a or b, and a the same as b.
//
//go:noescape
func sub(c, a, b *fe)
