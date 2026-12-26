package mldsa

type fieldElement uint32

// bitPackSignedTwoPower17NEON packs (2^17 - f[i]) mod q for 256 coefficients into 576
// bytes, 18 bits each, lowest bits first. Every f[i] must be below q; a decodable
// result needs f[i] in [0, 2^17] or in (q-2^17, q). The bits above bit 17 of any other
// value are ORed into the next field of its group of four, as in the original.
// dst must not overlap f. The running time does not depend on the values.
//
//go:noescape
func bitPackSignedTwoPower17NEON(dst *byte, f *fieldElement)
