package aeshash

// aeskeysched holds the per-process random key, of which Hash128 uses the first
// 16 bytes. The package that uses Hash128 has to fill it once before the first call.
var aeskeysched [48]byte

// Hash128 returns the low 64 bits of three rounds x = AESENC(x, x) that start from
// value ^ k, where k = AESENC(s, s) and s = (seed, 0x0010001000100010) ^ aeskeysched[:16].
// The result equals the one of the amd64 version with the same key. Needs the AES
// instructions.
//
//go:noescape
func Hash128(value [16]byte, seed uintptr) uintptr
