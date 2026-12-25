package xor

// bytesSVEsmall stores src0[i] ^ src1[i] in dst[i] for all i < size. Any size >= 0 is
// valid. Only size counts: the slice lengths are not read, all three buffers must have
// size bytes. dst may overlap src0 and src1 if it starts at or before them, on amd64
// only at the same place. Any other overlap may give wrong results. The main loop is
// NEON, the tail needs SVE.
//
//go:noescape
func bytesSVEsmall(dst, src0, src1 []byte, size int)
