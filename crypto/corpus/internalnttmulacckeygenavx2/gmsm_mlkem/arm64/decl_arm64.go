package mlkem

type fieldElement uint16

type nttElement [256]fieldElement

// internalNTTMulAccKeyGenNEON adds the product of lhs and rhs to acc, without
// the factor 2^-16 of internalNTTMulAcc, all modulo q = 3329, in the NTT domain
// (FIPS 203, Algorithms 11 and 12): coefficients 2i and 2i+1 are the residue
// modulo X^2 - 17^(2 BitRev7(i) + 1). The coefficients of all operands must be
// in [0, q); so are the results. Operands may be identical, but
// must not overlap partially.
//
//go:noescape
func internalNTTMulAccKeyGenNEON(acc, lhs, rhs *nttElement)
