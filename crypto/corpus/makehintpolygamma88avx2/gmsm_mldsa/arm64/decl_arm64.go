package mldsa

type fieldElement uint32

// makeHintPolyGamma88NEON sets hint[i] to 1 if adding ct0[i] to (w[i]-cs2[i]) mod q changes its
// HighBits for gamma2 = (q-1)/88, otherwise to 0, for 256 coefficients. All inputs
// must be in [0, q). hint may be one of the inputs. The running time does not depend on the values.
// Other values are not detected; their results can differ from amd64.
//
//go:noescape
func makeHintPolyGamma88NEON(ct0, cs2, w, hint *fieldElement)
