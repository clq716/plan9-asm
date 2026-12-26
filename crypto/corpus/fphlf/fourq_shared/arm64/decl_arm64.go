package fourq

// Fp is a number modulo 2^127-1, 16 bytes in little-endian order.
type Fp [16]byte

// fpHlf sets c = a/2 mod p, p = 2^127-1, by rotating the low 127 bits of a right
// by one; bit 127 of a is ignored, as on amd64. Half of p is p. c may alias a.
//
//go:noescape
func fpHlf(c, a *Fp)
