package mlkem

type fieldElement uint16

type ringElement [256]fieldElement

// ringDecodeAndDecompress5NEON writes Decompress_5(ByteDecode_5(b)) of FIPS 203 to
// f: round(3329*y/2^5) for every little-endian 5-bit field y of b. It reads exactly
// 160 bytes; b and f must not overlap.
//
//go:noescape
func ringDecodeAndDecompress5NEON(b *[160]byte, f *ringElement)
