package mlkem

const n = 256 // coefficients per polynomial

type fieldElement uint16

type nttElement [n]fieldElement

// internalInverseNTTNEON replaces f by its inverse number theoretic transform (FIPS 203,
// Algorithm 10) modulo q = 3329, multiplied by 2^16. The factor cancels the 2^-16 of
// the Montgomery products that precede it. The coefficients of f must be in [0, q);
// so are the results.
//
//go:noescape
func internalInverseNTTNEON(f *nttElement)
