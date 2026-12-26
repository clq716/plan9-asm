package mldsa

type fieldElement uint32

type nttElement [256]fieldElement

// nttMulNEON sets out[i] = lhs[i]*rhs[i]*2^-32 mod q, q = 8380417. The inputs must
// be in [0, q); so are the results. out may be the same array as lhs or rhs.
// Needs FEAT_RDM (Armv8.1).
// Other coefficients are not detected; their results can differ from amd64.
//
//go:noescape
func nttMulNEON(lhs, rhs, out *nttElement)
