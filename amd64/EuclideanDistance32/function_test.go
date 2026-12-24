package calc

import "testing"

func TestImpl_euclideanDistance32_AVX(t *testing.T) {
	Require___euclideanDistance32_AVX(t)
	Check___euclideanDistance32_AVX(t)
}
func BenchmarkImpl_euclideanDistance32_AVX(b *testing.B) {
	Require___euclideanDistance32_AVX(b)
	Measure___euclideanDistance32_AVX(b)
}

func TestImpl_euclideanDistance32_AVX512(t *testing.T) {
	Require___euclideanDistance32_AVX512(t)
	Check___euclideanDistance32_AVX512(t)
}
func BenchmarkImpl_euclideanDistance32_AVX512(b *testing.B) {
	Require___euclideanDistance32_AVX512(b)
	Measure___euclideanDistance32_AVX512(b)
}

func TestImpl_euclideanDistance32_AVX512_FMA(t *testing.T) {
	Require___euclideanDistance32_AVX512_FMA(t)
	Check___euclideanDistance32_AVX512_FMA(t)
}
func BenchmarkImpl_euclideanDistance32_AVX512_FMA(b *testing.B) {
	Require___euclideanDistance32_AVX512_FMA(b)
	Measure___euclideanDistance32_AVX512_FMA(b)
}

func TestImpl_euclideanDistance32_AVX_FMA(t *testing.T) {
	Require___euclideanDistance32_AVX_FMA(t)
	Check___euclideanDistance32_AVX_FMA(t)
}
func BenchmarkImpl_euclideanDistance32_AVX_FMA(b *testing.B) {
	Require___euclideanDistance32_AVX_FMA(b)
	Measure___euclideanDistance32_AVX_FMA(b)
}
