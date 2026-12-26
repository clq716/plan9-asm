package mldsa

type fieldElement uint32

// simpleBitPack6BitsNEON packs 256 coefficients into 192 bytes, six bits each,
// lowest bits first. The coefficients must be below 64.
// Larger ones are not detected: the bytes can differ from amd64, but no more are written.
// dst must not overlap f.
//
//go:noescape
func simpleBitPack6BitsNEON(dst *byte, f *fieldElement)
