package mldsa

const n = 256 // coefficients per polynomial

type fieldElement uint32

type nttElement [n]fieldElement

// internalInverseNTTNEON replaces f by its inverse number theoretic transform
// (FIPS 204, Algorithm 42) modulo q = 8380417, multiplied by 2^32. The factor
// makes up for the 2^-32 of an earlier Montgomery product. The coefficients of
// f must be in [0, q); so are the results.
//
//go:noescape
func internalInverseNTTNEON(f *nttElement)
