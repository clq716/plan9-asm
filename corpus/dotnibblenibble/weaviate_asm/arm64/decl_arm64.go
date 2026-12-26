package asm

// dotNibbleNibbleSVEAsm returns the sum of (a[i]&15)*(b[i]&15) + (a[i]>>4)*(b[i]>>4)
// over n bytes, modulo 2^32. n counts bytes, not nibbles, and may be 0. Exactly
// n bytes of each operand are read. It needs a CPU with SVE and the dot
// product instructions (FEAT_DotProd).
//
//go:noescape
func dotNibbleNibbleSVEAsm(a, b *byte, n int) uint32
