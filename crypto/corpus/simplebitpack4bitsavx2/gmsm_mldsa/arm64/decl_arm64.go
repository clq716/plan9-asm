package mldsa

type fieldElement uint32

// simpleBitPack4BitsNEON packs 256 coefficients into 128 bytes, four bits each, the
// first of a pair in the low half. The coefficients must be below 16.
// Larger ones are not detected: the bytes can differ from amd64, but no more are written.
// dst must not overlap f.
//
//go:noescape
func simpleBitPack4BitsNEON(dst *byte, f *fieldElement)
