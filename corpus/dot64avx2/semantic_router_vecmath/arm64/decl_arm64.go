package vecmath

// dot64SVE returns the sum of a[i]*b[i] over len(a) elements. len(b) is not
// checked: b must be at least as long as a. The slices may overlap. The sum is
// grouped differently from amd64 and always uses fused multiply-add: the difference
// to amd64 is small compared with the sum of the magnitudes of the terms, but not
// always with the result, and a partial sum may overflow on one side only.
// It needs a CPU with SVE.
//
//go:noescape
func dot64SVE(a, b []float64) float64
