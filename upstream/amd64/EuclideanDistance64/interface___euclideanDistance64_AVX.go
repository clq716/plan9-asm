//go:build amd64 && !nosimd

package calc

//go:noescape
func __euclideanDistance64_AVX(a, b []float64) float64
