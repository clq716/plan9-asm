package asm

// dotByteNibbleSVEAsm returns the sum of q[i]*(packed[i]&15) + q[half+i]*(packed[i]>>4)
// for i < half, modulo 2^32. q holds 2*half unsigned bytes, packed half bytes;
// nothing else is read. half may be 0. It needs a CPU with SVE and the dot
// product instructions (FEAT_DotProd).
//
//go:noescape
func dotByteNibbleSVEAsm(q, packed *byte, half int) uint32
