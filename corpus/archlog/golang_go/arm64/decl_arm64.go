package math

// archLog returns the natural logarithm of x: NaN for x < 0, -Inf for ±0, x for
// +Inf and NaN. For normal x the result equals the amd64 version bit for bit. For
// subnormal x the amd64 version is wrong (it misses the normalisation); this one
// returns the logarithm.
//
//go:noescape
func archLog(x float64) float64
