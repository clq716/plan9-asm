package xor

// matrixSVEsmall stores src[0][i] ^ src[1][i] ^ ... in dst[i] for all i < len(dst). Any
// length is valid, including 0. Every source must have at least len(dst) bytes, this is
// not checked. One source is copied, without sources dst is left as it is; the amd64
// original needs two sources and a dst that is not empty. dst may overlap any of the
// sources if it starts at or before them, on amd64 only at the same place. Any other
// overlap may give wrong results. The main loop is NEON with EOR3 (SHA3 extension), the
// tail needs SVE.
//
//go:noescape
func matrixSVEsmall(dst []byte, src [][]byte)
