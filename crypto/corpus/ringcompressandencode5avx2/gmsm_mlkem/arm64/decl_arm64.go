package mlkem

type fieldElement uint16

type ringElement [256]fieldElement

// ringCompressAndEncode5NEON writes ByteEncode_5(Compress_5(f)) of FIPS 203 to
// out[:160]: round(2^5*x/3329) mod 2^5 for every coefficient x, as consecutive
// little-endian 5-bit fields. The coefficients must be in [0,3329). len(out) is not
// checked and must be at least 160; out and f must not overlap.
//
//go:noescape
func ringCompressAndEncode5NEON(out []byte, f *ringElement)
