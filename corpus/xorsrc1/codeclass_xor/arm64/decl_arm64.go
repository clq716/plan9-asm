package xor

// xorSrc1 stores src0[i] ^ src1[i] in dst[i] for all i < len(src1). Any length is
// valid, including 0. dst and src0 must be at least as long, this is not checked. Any
// alignment is valid; the amd64 original needs a src1 aligned to 16 bytes. dst may
// overlap src0 and src1 if it starts at or before them, on amd64 only at the same
// place. Any other overlap may give wrong results. The main loop is NEON, the tail
// needs SVE.
//
//go:noescape
func xorSrc1(dst, src0, src1 []byte)
