package mldsa

type fieldElement uint32

type ringElement [256]fieldElement

// bitUnpackSignedTwoPower19NEON reads 256 fields v of 20 bits, lowest bits first, from the
// 640 bytes at b and sets f[i] = (2^19 - v) mod q. Every input is valid; exactly 640
// bytes are read. b must not overlap f. The running time does not depend on the values.
//
//go:noescape
func bitUnpackSignedTwoPower19NEON(b *byte, f *ringElement)
