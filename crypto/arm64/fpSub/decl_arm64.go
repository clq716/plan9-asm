package fourq

// Fp is a number modulo 2^127-1, 16 bytes in little-endian order.
type Fp [16]byte

// fpSub sets c = a-b mod p, p = 2^127-1. Operands and result are in [0, p]; 0
// and p both stand for zero, and the result is the same encoding as on amd64.
// c may alias a and b.
//
//go:noescape
func fpSub(c, a, b *Fp)
