package mlkem

type fieldElement uint16

type ringElement [256]fieldElement

// ringCompressAndEncode1NEON writes ByteEncode_1(Compress_1(f)) of FIPS 203 to
// out[:32]: round(2^1*x/3329) mod 2^1 for every coefficient x, as consecutive
// little-endian 1-bit fields. The coefficients must be in [0,3329). len(out) is not
// checked and must be at least 32; out and f must not overlap.
//
//go:noescape
func ringCompressAndEncode1NEON(out []byte, f *ringElement)
