package mldsa

type fieldElement uint32

// decomposeSubToR0Gamma32NEON sets out[i] to the low part r0 of Decompose((w[i]-cs2[i]) mod q) for
// gamma2 = (q-1)/32 and 256 coefficients. All inputs must be in [0, q). Results
// are in [-gamma2, gamma2]. out may be w or cs2. The running time does not depend on the values.
//
//go:noescape
func decomposeSubToR0Gamma32NEON(w, cs2 *fieldElement, out *int32)
