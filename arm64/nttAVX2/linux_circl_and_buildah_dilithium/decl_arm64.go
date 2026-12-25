package dilithium

// nttNEON is the forward number theoretic transform of circl's Dilithium
// (Poly.NTT), modulo q = 8380417, in place and in bit-reversed order. The
// coefficients must be at most 2q; the results are at most 18q and are exactly
// the unreduced representatives that the portable version returns.
// Needs FEAT_RDM (Armv8.1).
//
//go:noescape
func nttNEON(p *[256]uint32)
