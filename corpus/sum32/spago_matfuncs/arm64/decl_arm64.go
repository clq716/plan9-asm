package matfuncs

// SumSVE32 returns the sum of x, +0 for an empty slice. The grouping differs from
// amd64 and does not depend on the address of x: the difference to amd64 is small
// compared with the sum of the magnitudes of the terms, but not always with the
// result, and a partial sum may overflow on one side only. It needs a CPU
// with SVE.
//
//go:noescape
func SumSVE32(x []float32) float32
