package mlkem

const n = 256 // coefficients per polynomial

type fieldElement uint16

type ringElement [n]fieldElement

// internalNTTNEON replaces f by its number theoretic transform (FIPS 203,
// Algorithm 9) modulo q = 3329. The coefficients of f must be in [0, q); so are the
// results. Whether f holds plain or Montgomery representatives does not matter, the
// transform is linear.
//
//go:noescape
func internalNTTNEON(f *ringElement)
