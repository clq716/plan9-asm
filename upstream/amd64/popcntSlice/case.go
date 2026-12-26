package roaring

import "testing"
import "math/bits"
import "math/rand"

func sample(n int) ([]uint64, []uint64) {
	r := rand.New(rand.NewSource(42))
	a, m := make([]uint64, n), make([]uint64, n)
	for i := range a {
		a[i] = r.Uint64()
		m[i] = r.Uint64()
	}
	return a, m
}

func Check__popcntSliceAVX2(t *testing.T) {

	for _, n := range []int{0, 1, 2, 3, 4, 7, 8, 15, 16, 17, 31, 32, 33, 63, 64, 65, 1023, 1024, 1025} {
		a, m := sample(n)
		var want uint64
		for i, x := range a {
			_ = i
			_ = m
			want += uint64(bits.OnesCount64(x))
		}
		if got := _popcntSliceAVX2(a); got != want {
			t.Fatalf("n=%d got=%d want=%d", n, got, want)
		}
	}
}
func Measure__popcntSliceAVX2(b *testing.B) {
	a, m := sample(1024)
	_ = m
	b.SetBytes(int64(len(a) * 8))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_popcntSliceAVX2(a)
	}
}

func Check_popcntSliceAVX512(t *testing.T) {

	for _, n := range []int{0, 1, 2, 3, 4, 7, 8, 15, 16, 17, 31, 32, 33, 63, 64, 65, 1023, 1024, 1025} {
		a, m := sample(n)
		var want uint64
		for i, x := range a {
			_ = i
			_ = m
			want += uint64(bits.OnesCount64(x))
		}
		if got := popcntSliceAVX512(a); got != want {
			t.Fatalf("n=%d got=%d want=%d", n, got, want)
		}
	}
}
func Measure_popcntSliceAVX512(b *testing.B) {
	a, m := sample(1024)
	_ = m
	b.SetBytes(int64(len(a) * 8))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		popcntSliceAVX512(a)
	}
}
