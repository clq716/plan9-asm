//go:build amd64 && !nosimd

package calc

//go:noescape
func __euclideanDistance64_AVX_FMA(a, b []float64) float64
