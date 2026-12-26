package mlkem

type fieldElement uint16

type ringElement [256]fieldElement

// ringDecodeAndDecompress4NEON writes Decompress_4(ByteDecode_4(b)) of FIPS 203 to
// f: round(3329*y/2^4) for every little-endian 4-bit field y of b. It reads exactly
// 128 bytes; b and f must not overlap.
//
//go:noescape
func ringDecodeAndDecompress4NEON(b *[128]byte, f *ringElement)
