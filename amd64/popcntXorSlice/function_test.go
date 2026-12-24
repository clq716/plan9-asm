package roaring

import "testing"

func TestImpl_popcntXorSliceAVX2(t *testing.T) {
	Require__popcntXorSliceAVX2(t)
	Check__popcntXorSliceAVX2(t)
}
func BenchmarkImpl_popcntXorSliceAVX2(b *testing.B) {
	Require__popcntXorSliceAVX2(b)
	Measure__popcntXorSliceAVX2(b)
}

func TestImpl_popcntXorSliceAVX512(t *testing.T) {
	Require_popcntXorSliceAVX512(t)
	Check_popcntXorSliceAVX512(t)
}
func BenchmarkImpl_popcntXorSliceAVX512(b *testing.B) {
	Require_popcntXorSliceAVX512(b)
	Measure_popcntXorSliceAVX512(b)
}
