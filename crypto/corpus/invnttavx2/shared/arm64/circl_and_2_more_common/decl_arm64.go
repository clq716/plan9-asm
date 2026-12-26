package common

// invNttNEON is the inverse number theoretic transform of circl's Kyber
// (Poly.InvNTT) times 2^16, modulo q = 3329, in place. The coefficients must be in
// the "tangled" order of nttNEON and tangleNEON and should be at most q in absolute
// value; the results are in normal order and at most q in absolute value.
// The results are not reduced to [0, q), but exactly the representatives of the
// AVX2 version, also for other inputs, where sums wrap modulo 2^16. The portable
// version may return other representatives.
//
//go:noescape
func invNttNEON(p *[256]int16)
