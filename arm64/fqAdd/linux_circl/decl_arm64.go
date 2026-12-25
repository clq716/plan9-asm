package fourq

// Fq is c[0] + c[1]*i.
type Fq [2]Fp

// Fp is a number modulo 2^127-1, 16 bytes in little-endian order.
type Fp [16]byte

// fqAdd sets c = a+b in GF(p^2), p = 2^127-1. All components are in [0, p]; 0
// and p both stand for zero, and the result is the same encoding as on amd64.
// c may alias a and b.
//
//go:noescape
func fqAdd(c, a, b *Fq)
