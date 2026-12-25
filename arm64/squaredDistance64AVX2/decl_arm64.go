package vecmath

// squaredDistance64SVE returns the sum of (a[i]-b[i])^2 over len(a) elements.
// len(b) is not checked: b must be at least as long as a. The slices may overlap.
// The sum is grouped differently from amd64 and always uses fused
// multiply-add, so the last bits may differ from amd64. It needs a CPU with
// SVE.
//
//go:noescape
func squaredDistance64SVE(a, b []float64) float64
