package mlkem

type fieldElement uint16

type ringElement [256]fieldElement

// ringCompressAndEncode10NEON writes ByteEncode_10(Compress_10(f)) of FIPS 203 to
// out[:320]: round(2^10*x/3329) mod 2^10 for every coefficient x, as consecutive
// little-endian 10-bit fields. The coefficients must be in [0,3329). len(out) is not
// checked and must be at least 320; out and f must not overlap.
// Other coefficients are not detected: their fields can differ from amd64, but no more
// than the 320 bytes are written.
//
//go:noescape
func ringCompressAndEncode10NEON(out []byte, f *ringElement)
