package roaring

import "testing"

func TestImpl_popcntSliceAVX2(t *testing.T) {
	Require__popcntSliceAVX2(t)
	Check__popcntSliceAVX2(t)
}
func BenchmarkImpl_popcntSliceAVX2(b *testing.B) {
	Require__popcntSliceAVX2(b)
	Measure__popcntSliceAVX2(b)
}

func TestImpl_popcntSliceAVX512(t *testing.T) {
	Require_popcntSliceAVX512(t)
	Check_popcntSliceAVX512(t)
}
func BenchmarkImpl_popcntSliceAVX512(b *testing.B) {
	Require_popcntSliceAVX512(b)
	Measure_popcntSliceAVX512(b)
}
