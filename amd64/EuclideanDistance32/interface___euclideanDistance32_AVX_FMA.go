//go:build amd64 && !nosimd

package calc

//go:noescape
func __euclideanDistance32_AVX_FMA(a, b []float32) float32
