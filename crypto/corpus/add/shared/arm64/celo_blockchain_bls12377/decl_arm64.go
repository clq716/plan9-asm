package bls12377

// fe is a field element, six 64-bit limbs, least significant first.
type fe [6]uint64

// add sets c = a + b mod p for the BLS12-377 base field modulus p.
// The 384-bit sum loses its carry and p is subtracted once if the sum is at least p.
// The result is fully reduced if the input is; larger inputs give the same 384 bits as on amd64.
// c may be the same variable as a or b, and a the same as b.
//
//go:noescape
func add(c, a, b *fe)
