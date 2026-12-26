package slices

import "testing"
import "slices"

func sample(n int) ([]uint64, []uint64) {
	a, b := make([]uint64, n), make([]uint64, n)
	for i := range a {
		a[i] = uint64(i*13 - 5)
		b[i] = uint64(i*73 + 26)
	}
	return a, b
}
func Check(t *testing.T) {

	for _, n := range []int{0, 1, 3, 7, 8, 15, 16, 17, 32, 33, 63, 128, 1025} {
		a, b := sample(n)
		want := append([]uint64(nil), a...)
		for i, v := range b {
			want[i] += v
		}
		sumUint64(a, b)
		if !slices.Equal(a, want) {
			t.Fatalf("wrong sum for n=%d", n)
		}
	}
}
func Measure(b *testing.B) {
	a, y := sample(1024)
	b.SetBytes(int64(len(a) * 16))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sumUint64(a, y)
	}
}
