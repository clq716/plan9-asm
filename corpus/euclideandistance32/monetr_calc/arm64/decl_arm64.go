package calc

// __euclideanDistance32SVE returns the sum of (a[i]-b[i])^2 over len(a) elements. No square root
// is taken. The amd64 versions need a non-zero multiple of 32 elements; here every
// length works, and an empty a gives 0.
// len(b) is not checked: b must be at least as long as a. The slices may overlap.
// The sum is grouped differently from amd64 and always uses fused
// multiply-add, so the last bits may differ from amd64. It needs a CPU with
// SVE.
//
//go:noescape
func __euclideanDistance32SVE(a, b []float32) float32
