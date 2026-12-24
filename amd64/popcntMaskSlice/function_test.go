package roaring

import "testing"

func TestImpl_popcntMaskSliceAVX2(t *testing.T) {
	Require__popcntMaskSliceAVX2(t)
	Check__popcntMaskSliceAVX2(t)
}
func BenchmarkImpl_popcntMaskSliceAVX2(b *testing.B) {
	Require__popcntMaskSliceAVX2(b)
	Measure__popcntMaskSliceAVX2(b)
}

func TestImpl_popcntMaskSliceAVX512(t *testing.T) {
	Require_popcntMaskSliceAVX512(t)
	Check_popcntMaskSliceAVX512(t)
}
func BenchmarkImpl_popcntMaskSliceAVX512(b *testing.B) {
	Require_popcntMaskSliceAVX512(b)
	Measure_popcntMaskSliceAVX512(b)
}
