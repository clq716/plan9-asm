package calc

import "testing"

func TestImpl_euclideanDistance64_AVX(t *testing.T) {
	Require___euclideanDistance64_AVX(t)
	Check___euclideanDistance64_AVX(t)
}
func BenchmarkImpl_euclideanDistance64_AVX(b *testing.B) {
	Require___euclideanDistance64_AVX(b)
	Measure___euclideanDistance64_AVX(b)
}

func TestImpl_euclideanDistance64_AVX512(t *testing.T) {
	Require___euclideanDistance64_AVX512(t)
	Check___euclideanDistance64_AVX512(t)
}
func BenchmarkImpl_euclideanDistance64_AVX512(b *testing.B) {
	Require___euclideanDistance64_AVX512(b)
	Measure___euclideanDistance64_AVX512(b)
}

func TestImpl_euclideanDistance64_AVX512_FMA(t *testing.T) {
	Require___euclideanDistance64_AVX512_FMA(t)
	Check___euclideanDistance64_AVX512_FMA(t)
}
func BenchmarkImpl_euclideanDistance64_AVX512_FMA(b *testing.B) {
	Require___euclideanDistance64_AVX512_FMA(b)
	Measure___euclideanDistance64_AVX512_FMA(b)
}

func TestImpl_euclideanDistance64_AVX_FMA(t *testing.T) {
	Require___euclideanDistance64_AVX_FMA(t)
	Check___euclideanDistance64_AVX_FMA(t)
}
func BenchmarkImpl_euclideanDistance64_AVX_FMA(b *testing.B) {
	Require___euclideanDistance64_AVX_FMA(b)
	Measure___euclideanDistance64_AVX_FMA(b)
}
