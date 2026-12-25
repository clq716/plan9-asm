package dilithium

// invNttNEON is the inverse number theoretic transform of circl's Dilithium
// (Poly.InvNTT) times 2^32, modulo q = 8380417, in place. The coefficients must
// be at most 2q; the results are at most 2q and are exactly the unreduced
// representatives that the portable version returns.
// Needs FEAT_RDM (Armv8.1).
//
//go:noescape
func invNttNEON(p *[256]uint32)
