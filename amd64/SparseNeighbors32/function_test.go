package calc

import "testing"

func TestImpl_sparseNeighbors32_AVX(t *testing.T) {
	Require___sparseNeighbors32_AVX(t)
	Check___sparseNeighbors32_AVX(t)
}
func BenchmarkImpl_sparseNeighbors32_AVX(b *testing.B) {
	Require___sparseNeighbors32_AVX(b)
	Measure___sparseNeighbors32_AVX(b)
}

func TestImpl_sparseNeighbors32_AVX512(t *testing.T) {
	Require___sparseNeighbors32_AVX512(t)
	Check___sparseNeighbors32_AVX512(t)
}
func BenchmarkImpl_sparseNeighbors32_AVX512(b *testing.B) {
	Require___sparseNeighbors32_AVX512(b)
	Measure___sparseNeighbors32_AVX512(b)
}

func TestImpl_sparseNeighbors32_AVX512VL(t *testing.T) {
	Require___sparseNeighbors32_AVX512VL(t)
	Check___sparseNeighbors32_AVX512VL(t)
}
func BenchmarkImpl_sparseNeighbors32_AVX512VL(b *testing.B) {
	Require___sparseNeighbors32_AVX512VL(b)
	Measure___sparseNeighbors32_AVX512VL(b)
}
