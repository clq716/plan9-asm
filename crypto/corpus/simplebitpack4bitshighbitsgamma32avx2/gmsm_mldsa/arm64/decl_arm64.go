package mldsa

type fieldElement uint32

// simpleBitPack4BitsHighBitsGamma32NEON packs HighBits of 256 coefficients for gamma2 = (q-1)/32
// into 128 bytes, four bits each, the first of a pair in the low half. The
// coefficients must be in [0, q). dst must not overlap f. The running time does not depend on the values.
// Other values are not detected; their results can differ from amd64.
//
//go:noescape
func simpleBitPack4BitsHighBitsGamma32NEON(dst *byte, f *fieldElement)
