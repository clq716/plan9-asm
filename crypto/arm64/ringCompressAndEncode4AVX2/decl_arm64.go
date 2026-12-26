package mlkem

type fieldElement uint16

type ringElement [256]fieldElement

// ringCompressAndEncode4NEON writes ByteEncode_4(Compress_4(f)) of FIPS 203 to
// out[:128]: round(2^4*x/3329) mod 2^4 for every coefficient x, as consecutive
// little-endian 4-bit fields. The coefficients must be in [0,3329). len(out) is not
// checked and must be at least 128; out and f must not overlap.
//
//go:noescape
func ringCompressAndEncode4NEON(out []byte, f *ringElement)
