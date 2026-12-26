package mldsa

type fieldElement uint32

type ringElement [256]fieldElement

// bitUnpackSignedTwoPower17NEON reads 256 fields v of 18 bits, lowest bits first, from the
// 576 bytes at b and sets f[i] = (2^17 - v) mod q. Every input is valid; exactly 576
// bytes are read. b must not overlap f. The running time does not depend on the values.
//
//go:noescape
func bitUnpackSignedTwoPower17NEON(b *byte, f *ringElement)
