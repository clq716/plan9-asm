package roaring

import "testing"

func TestImpl_popcntAndSliceAVX2(t *testing.T) {
	Require__popcntAndSliceAVX2(t)
	Check__popcntAndSliceAVX2(t)
}
func BenchmarkImpl_popcntAndSliceAVX2(b *testing.B) {
	Require__popcntAndSliceAVX2(b)
	Measure__popcntAndSliceAVX2(b)
}

func TestImpl_popcntAndSliceAVX512(t *testing.T) {
	Require_popcntAndSliceAVX512(t)
	Check_popcntAndSliceAVX512(t)
}
func BenchmarkImpl_popcntAndSliceAVX512(b *testing.B) {
	Require_popcntAndSliceAVX512(b)
	Measure_popcntAndSliceAVX512(b)
}
