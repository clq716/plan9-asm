package delta

import "testing"
import "slices"

func Check_decodeBlockInt32AVX2(t *testing.T) {

	for _, n := range []int{1, 2, 7, 8, 9, 15, 16, 17, 31, 32, 64, 128} {
		a := make([]int32, n)
		for i := range a {
			a[i] = int32((i * 7) % 13)
		}
		want := append([]int32{}, a...)
		last := int32(-17)
		for i, d := range a {
			last += d - 5
			want[i] = last
		}
		got := decodeBlockInt32AVX2(a, -5, -17)
		if got != last || !slices.Equal(a, want) {
			t.Fatalf("n=%d got=%d %v want=%d %v", n, got, a, last, want)
		}
	}
}
func Measure_decodeBlockInt32AVX2(b *testing.B) {
	var a [128]int32
	for j := range a {
		a[j] = int32(j)
	}
	b.SetBytes(int64(512))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		decodeBlockInt32AVX2(a[:], -5, 17)
	}
}

func Check_decodeBlockInt32Default(t *testing.T) {

	for _, n := range []int{1, 2, 7, 8, 9, 15, 16, 17, 31, 32, 64, 128} {
		a := make([]int32, n)
		for i := range a {
			a[i] = int32((i * 7) % 13)
		}
		want := append([]int32{}, a...)
		last := int32(-17)
		for i, d := range a {
			last += d - 5
			want[i] = last
		}
		got := decodeBlockInt32Default(a, -5, -17)
		if got != last || !slices.Equal(a, want) {
			t.Fatalf("n=%d got=%d %v want=%d %v", n, got, a, last, want)
		}
	}
}
func Measure_decodeBlockInt32Default(b *testing.B) {
	var a [128]int32
	for j := range a {
		a[j] = int32(j)
	}
	b.SetBytes(int64(512))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		decodeBlockInt32Default(a[:], -5, 17)
	}
}
