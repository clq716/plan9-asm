package fourq

// Fp is a number modulo 2^127-1, 16 bytes in little-endian order.
type Fp [16]byte

// fpSqr sets c = a*a mod p, p = 2^127-1. The operand must be in [0, p], the
// result is; 0 and p both stand for zero, and the result is the same encoding as
// on amd64. c may alias a.
//
//go:noescape
func fpSqr(c, a *Fp)
