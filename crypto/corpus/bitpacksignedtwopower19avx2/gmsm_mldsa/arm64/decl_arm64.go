package mldsa

type fieldElement uint32

// bitPackSignedTwoPower19NEON packs (2^19 - f[i]) mod q for 256 coefficients into 640
// bytes, 20 bits each, lowest bits first. Every f[i] must be below q; a decodable
// result needs f[i] in [0, 2^19] or in (q-2^19, q). The bits above bit 19 of any other
// value are ORed into the next field of its group of four, as in the original.
// dst must not overlap f. The running time does not depend on the values.
//
//go:noescape
func bitPackSignedTwoPower19NEON(dst *byte, f *fieldElement)
