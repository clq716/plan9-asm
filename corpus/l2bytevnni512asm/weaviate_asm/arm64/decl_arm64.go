package asm

// l2ByteSVEAsm returns the sum of (a[i]-b[i])^2 over n unsigned bytes, modulo
// 2^32. n may be 0. Exactly n bytes of each operand are read. It needs a CPU
// with SVE and the dot product instructions (FEAT_DotProd).
//
//go:noescape
func l2ByteSVEAsm(a, b *byte, n int) uint32
