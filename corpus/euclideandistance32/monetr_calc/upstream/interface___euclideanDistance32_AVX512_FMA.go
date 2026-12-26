//go:build amd64 && !nosimd

package calc

//go:noescape
func __euclideanDistance32_AVX512_FMA(a, b []float32) float32
