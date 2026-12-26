package mlkem

type fieldElement uint16

type ringElement [256]fieldElement

// decodeAndDecompressU11NEON writes Decompress_11(ByteDecode_11(c)) of FIPS 203 to
// dst: round(3329*y/2^11) for every little-endian 11-bit field y, 352 bytes of c per
// element of dst. len(c) is not checked and must be at least 352*len(dst); nothing behind
// that is read. An empty dst is allowed. c and dst must not overlap.
//
//go:noescape
func decodeAndDecompressU11NEON(dst []ringElement, c []byte)
