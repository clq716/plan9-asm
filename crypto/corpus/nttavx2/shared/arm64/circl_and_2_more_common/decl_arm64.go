package common

// nttNEON is the forward number theoretic transform of circl's Kyber (Poly.NTT)
// modulo q = 3329, in place, without the division by any power of two. The
// coefficients should be at most q in absolute value; then the results are at
// most 7q. The results are not reduced, but exactly the representatives that the
// portable version computes, also for other inputs, where sums wrap modulo 2^16.
// The results are in "tangled" order: coefficient 64i + 4c + r (c < 16, r < 4) of
// the portable version is at 64i + 16r + c. mulHatNEON and invNttNEON expect this
// order; detangleNEON restores the normal one.
//
//go:noescape
func nttNEON(p *[256]int16)
