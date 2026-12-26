package asm

// Dot returns the sum of x[i]*y[i] over len(x) elements. len(y) is not checked: y
// must be at least as long as x. The slices may overlap. The sum is grouped
// differently from amd64 and always uses fused multiply-add: the difference to
// amd64 is small compared with the sum of the magnitudes of the terms, but not
// always with the result, and a partial sum may overflow on one side only.
// It needs a CPU with SVE.
//
//go:noescape
func Dot(x []float32, y []float32) float32
