package mldsa

const n = 256 // coefficients per polynomial

type fieldElement uint32

type ringElement [n]fieldElement

// internalNTTNEON replaces f by its number theoretic transform (FIPS 204,
// Algorithm 41) modulo q = 8380417. The coefficients of f must be in [0, q);
// so are the results. Whether f holds plain or Montgomery representatives
// does not matter, the transform is linear.
//
//go:noescape
func internalNTTNEON(f *ringElement)
