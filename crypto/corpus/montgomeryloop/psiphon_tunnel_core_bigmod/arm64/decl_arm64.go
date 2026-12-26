package bigmod

// montgomeryLoop computes d = (d + a*b + f*m) / 2^(63n) for the f below
// 2^(63n) that makes the division exact, with n = len(d) >= 1 limbs of 63 bits
// (little-endian order, bit 63 of every limb clear). m0inv is -m[0]^-1 mod
// 2^63. d holds the low 63n bits of the result, the return value is the bit
// above them. The caller clears d before and subtracts m once afterwards if
// needed. a, b and m must hold at least n limbs, the lengths are not checked;
// d must not overlap them, a and b may be the same. The result is undefined if
// bit 63 of an input limb is set. The running time depends only on n.
//
//go:noescape
func montgomeryLoop(d []uint, a []uint, b []uint, m []uint, m0inv uint) uint
