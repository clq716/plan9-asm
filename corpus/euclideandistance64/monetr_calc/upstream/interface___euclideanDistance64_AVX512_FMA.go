//go:build amd64 && !nosimd

package calc

//go:noescape
func __euclideanDistance64_AVX512_FMA(a, b []float64) float64
