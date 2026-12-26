package mldsa

type fieldElement uint32

// polyInfinityNormNEON returns the maximum of min(a[i], q-a[i]) over 256
// coefficients, q = 8380417. The coefficients must be in [0, q).
// Others are not detected; the result can then differ from amd64.
//
//go:noescape
func polyInfinityNormNEON(a *fieldElement) uint32
