package calc

import "testing"

func TestImpl_fastFourierTransform_AVX(t *testing.T) {
	Require___fastFourierTransform_AVX(t)
	Check___fastFourierTransform_AVX(t)
}
func BenchmarkImpl_fastFourierTransform_AVX(b *testing.B) {
	Require___fastFourierTransform_AVX(b)
	Measure___fastFourierTransform_AVX(b)
}

func TestImpl_fastFourierTransform_AVX512(t *testing.T) {
	Require___fastFourierTransform_AVX512(t)
	Check___fastFourierTransform_AVX512(t)
}
func BenchmarkImpl_fastFourierTransform_AVX512(b *testing.B) {
	Require___fastFourierTransform_AVX512(b)
	Measure___fastFourierTransform_AVX512(b)
}

func TestImpl_fastFourierTransform_AVX_FMA(t *testing.T) {
	Require___fastFourierTransform_AVX_FMA(t)
	Check___fastFourierTransform_AVX_FMA(t)
}
func BenchmarkImpl_fastFourierTransform_AVX_FMA(b *testing.B) {
	Require___fastFourierTransform_AVX_FMA(b)
	Measure___fastFourierTransform_AVX_FMA(b)
}
