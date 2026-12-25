package xor

// xorBytesSVE stores a[i] ^ b[i] in dst[i] for all i < n. Any n >= 0 is valid; the
// amd64 original does not return for n == 0. dst may overlap a and b if it starts at or
// before them, on amd64 only at the same place. Any other overlap may give wrong
// results. The main loop is NEON, the tail needs SVE.
//
//go:noescape
func xorBytesSVE(dst, a, b *byte, n int)
