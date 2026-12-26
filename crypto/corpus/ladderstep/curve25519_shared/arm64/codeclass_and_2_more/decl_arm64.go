package curve25519

// ladderstep performs one step of the Montgomery ladder of X25519 on
// inout = (x1, x2, z2, x3, z3), five field elements of five 51-bit limbs:
// (x2, z2) is doubled and (x3, z3) becomes (x2, z2) + (x3, z3), x1 being their
// difference. The limbs are exactly those of the amd64 original (SUPERCOP
// amd64-51): every product is carried once from all limbs at once and once from
// limb 0 to limb 4, sums are not carried, differences add 2p. Input limbs must
// not exceed 2^52-38, the lowest limb of 2p, otherwise a difference becomes negative
// and the result is wrong, as on amd64 (the ladder keeps the limbs below 2^51 + 2^15).
// x1 is only read.
//
//go:noescape
func ladderstep(inout *[5][5]uint64)
