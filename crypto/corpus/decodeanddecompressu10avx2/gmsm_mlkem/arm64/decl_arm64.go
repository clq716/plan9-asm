package mlkem

type fieldElement uint16

type ringElement [256]fieldElement

// decodeAndDecompressU10NEON writes Decompress_10(ByteDecode_10(c)) of FIPS 203 to
// dst: round(3329*y/2^10) for every little-endian 10-bit field y, 320 bytes of c per
// element of dst. len(c) is not checked and must be at least 320*len(dst); nothing behind
// that is read. An empty dst is allowed. c and dst must not overlap.
//
//go:noescape
func decodeAndDecompressU10NEON(dst []ringElement, c []byte)
