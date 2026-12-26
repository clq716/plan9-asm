package aeshash

// aeskeysched holds the per-process random round keys. The package that uses
// Hash32 has to fill it once before the first call.
var aeskeysched [48]byte

// Hash32 returns the low 64 bits of three AESENC rounds with the keys
// aeskeysched[0:16], [16:32] and [32:48] on the block (seed, value). The result
// equals the one of the amd64 version with the same keys. Needs the AES instructions.
//
//go:noescape
func Hash32(value uint32, seed uintptr) uintptr
