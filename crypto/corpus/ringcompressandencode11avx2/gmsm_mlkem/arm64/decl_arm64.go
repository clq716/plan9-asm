package mlkem

type fieldElement uint16

type ringElement [256]fieldElement

// ringCompressAndEncode11NEON writes ByteEncode_11(Compress_11(f)) of FIPS 203 to
// out[:352]: round(2^11*x/3329) mod 2^11 for every coefficient x, as consecutive
// little-endian 11-bit fields. The coefficients must be in [0,3329). len(out) is not
// checked and must be at least 352; out and f must not overlap.
// Other coefficients are not detected: their fields can differ from amd64, but no more
// than the 352 bytes are written.
//
//go:noescape
func ringCompressAndEncode11NEON(out []byte, f *ringElement)
