package roaring

import "testing"

func TestImpl_popcntOrSliceAVX2(t *testing.T) {
	Require__popcntOrSliceAVX2(t)
	Check__popcntOrSliceAVX2(t)
}
func BenchmarkImpl_popcntOrSliceAVX2(b *testing.B) {
	Require__popcntOrSliceAVX2(b)
	Measure__popcntOrSliceAVX2(b)
}

func TestImpl_popcntOrSliceAVX512(t *testing.T) {
	Require_popcntOrSliceAVX512(t)
	Check_popcntOrSliceAVX512(t)
}
func BenchmarkImpl_popcntOrSliceAVX512(b *testing.B) {
	Require_popcntOrSliceAVX512(b)
	Measure_popcntOrSliceAVX512(b)
}
