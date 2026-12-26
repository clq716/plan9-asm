package fourq

// Fq is c[0] + c[1]*i.
type Fq [2]Fp

// Fp is a number modulo 2^127-1, 16 bytes in little-endian order.
type Fp [16]byte

// fqMul sets c = a*b in GF(p^2) = GF(p)[i], i^2 = -1, p = 2^127-1. All components
// must be in [0, p]; 0 and p both stand for zero. c[0] is always below p, where
// amd64 may return p for zero; c[1] is the same encoding as on the BMI2 path of
// amd64. c may alias a and b.
//
//go:noescape
func fqMul(c, a, b *Fq)
