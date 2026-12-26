package f64

// L1Norm returns the sum of |x[i]|. The grouping of the sum differs from amd64,
// so results may differ in the last bits. The result is +Inf if x contains
// infinities and no NaN; the amd64 version may return NaN then. It needs a
// CPU with SVE.
//
//go:noescape
func L1Norm(x []float64) (sum float64)
