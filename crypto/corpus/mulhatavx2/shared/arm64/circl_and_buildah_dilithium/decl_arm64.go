package dilithium

// mulHatNEON sets p[i] = (a[i]*b[i] + m*q) / 2^32 with q = 8380417 and
// m = -a[i]*b[i]/q modulo 2^32: the Montgomery product, at most 2q and not
// reduced any further. Every a[i] and b[i] must be below 2^31 and every product
// a[i]*b[i] at most q*2^32 (22q times 22q is allowed). p may be equal to a, b or
// both; other overlaps are not allowed. Needs FEAT_RDM (Armv8.1).
//
//go:noescape
func mulHatNEON(p *[256]uint32, a *[256]uint32, b *[256]uint32)
