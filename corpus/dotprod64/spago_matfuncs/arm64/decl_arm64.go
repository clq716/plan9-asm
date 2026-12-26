package matfuncs

// DotProdSVE64 returns the sum of x1[i]*x2[i] over len(x1) elements. len(x2) is not
// checked: x2 must be at least as long as x1. The slices may overlap. The sum is
// grouped differently from amd64 and always uses fused multiply-add: the difference
// to amd64 is small compared with the sum of the magnitudes of the terms, but not
// always with the result, and a partial sum may overflow on one side only.
// It needs a CPU with SVE.
//
//go:noescape
func DotProdSVE64(x1 []float64, x2 []float64) float64
