package fourq

// Fp is a number modulo 2^127-1, 16 bytes in little-endian order.
type Fp [16]byte

// fpMod replaces c = p by 0, p = 2^127-1, and leaves smaller values alone. For
// c > p, which no function of this package returns, it subtracts p once, except that
// 2^128-1 keeps its value.
//
//go:noescape
func fpMod(c *Fp)
