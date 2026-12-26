package calc

import "testing"

func TestImpl_inverseFastFourierTransform_AVX(t *testing.T) {
	Require___inverseFastFourierTransform_AVX(t)
	Check___inverseFastFourierTransform_AVX(t)
}
func BenchmarkImpl_inverseFastFourierTransform_AVX(b *testing.B) {
	Require___inverseFastFourierTransform_AVX(b)
	Measure___inverseFastFourierTransform_AVX(b)
}

func TestImpl_inverseFastFourierTransform_AVX512(t *testing.T) {
	Require___inverseFastFourierTransform_AVX512(t)
	Check___inverseFastFourierTransform_AVX512(t)
}
func BenchmarkImpl_inverseFastFourierTransform_AVX512(b *testing.B) {
	Require___inverseFastFourierTransform_AVX512(b)
	Measure___inverseFastFourierTransform_AVX512(b)
}

func TestImpl_inverseFastFourierTransform_AVX_FMA(t *testing.T) {
	Require___inverseFastFourierTransform_AVX_FMA(t)
	Check___inverseFastFourierTransform_AVX_FMA(t)
}
func BenchmarkImpl_inverseFastFourierTransform_AVX_FMA(b *testing.B) {
	Require___inverseFastFourierTransform_AVX_FMA(b)
	Measure___inverseFastFourierTransform_AVX_FMA(b)
}
