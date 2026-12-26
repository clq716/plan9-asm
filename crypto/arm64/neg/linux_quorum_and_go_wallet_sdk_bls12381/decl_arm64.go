package bls12381

// fe is a field element, six 64-bit limbs, least significant first.
type fe [6]uint64

// _neg sets c = p - a for the BLS12-381 base field modulus p.
// This is a plain 384-bit subtraction: a = 0 gives p, a > p wraps around modulo 2^384.
// c may be the same variable as a.
//
//go:noescape
func _neg(c, a *fe)
