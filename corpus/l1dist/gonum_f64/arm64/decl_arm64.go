package f64

// L1Dist returns the sum of |s[i]-t[i]| over min(len(s), len(t)) elements. The
// grouping of the sum differs from amd64, so results may differ in the last
// bits. It needs a CPU with SVE.
//
//go:noescape
func L1Dist(s, t []float64) float64
