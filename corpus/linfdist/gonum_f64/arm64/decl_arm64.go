package f64

// LinfDist returns the largest |s[i]-t[i]| over min(len(s), len(t)) elements, 0 if
// there are none. A NaN difference gives the same result as on amd64: it replaces
// the maximum of the elements before it at positions of the same parity and is
// itself replaced by the next one, so it is usually lost. A zero result is
// always +0, whereas amd64 may return -0 if s and t hold zeros of different signs. It
// needs a CPU with SVE.
//
//go:noescape
func LinfDist(s, t []float64) float64
