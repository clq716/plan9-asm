package mldsa

type fieldElement uint32

type nttElement [256]fieldElement

// nttMulAccNEON sets acc[i] = acc[i] + lhs[i]*rhs[i]*2^-32 mod q, q = 8380417. All
// inputs must be in [0, q); so are the results. acc may be the same array as
// lhs or rhs. Needs FEAT_RDM (Armv8.1).
// Other coefficients are not detected; their results can differ from amd64.
//
//go:noescape
func nttMulAccNEON(lhs, rhs, acc *nttElement)
