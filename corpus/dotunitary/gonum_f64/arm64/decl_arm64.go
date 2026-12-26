package f64

// DotUnitary returns the sum of x[i]*y[i] over len(x) elements; y must be at least
// as long as x. The sum is grouped differently from amd64 and always uses fused
// multiply-add: the difference to amd64 is small compared with the sum of the
// magnitudes of the terms, but not always with the result, and a partial sum may
// overflow on one side only. It needs a CPU with SVE.
//
//go:noescape
func DotUnitary(x, y []float64) (sum float64)
