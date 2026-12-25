package fourq

// Fq is c[0] + c[1]*i.
type Fq [2]Fp

// Fp is a number modulo 2^127-1, 16 bytes in little-endian order.
type Fp [16]byte

// fqSqr sets c = a*a in GF(p^2) = GF(p)[i], i^2 = -1, p = 2^127-1. Both components
// must be in [0, p]; 0 and p both stand for zero. The result is the same encoding
// as on the BMI2 path of amd64 (circl version). c may alias a.
//
//go:noescape
func fqSqr(c, a *Fq)
