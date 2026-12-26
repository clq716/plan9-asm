package mldsa

type fieldElement uint32

// simpleBitPack6BitsHighBitsGamma88NEON packs HighBits of 256 coefficients for gamma2 = (q-1)/88
// into 192 bytes, six bits each, lowest bits first. The coefficients must be in
// [0, q). dst must not overlap f. The running time does not depend on the values.
// Other values are not detected; their results can differ from amd64.
//
//go:noescape
func simpleBitPack6BitsHighBitsGamma88NEON(dst *byte, f *fieldElement)
