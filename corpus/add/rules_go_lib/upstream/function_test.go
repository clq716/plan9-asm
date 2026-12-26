package lib

import "testing"

func TestImplementation(t *testing.T) {
	const hi = 1<<63 - 1
	const lo = -1 << 63
	for _, pair := range [][2]int64{{0, 0}, {13, 5}, {-9, 4}, {11, -17}, {-8, -21}, {hi, 1}, {lo, 1}, {hi, -1}, {lo, -1}, {lo, hi}} {
		a, b := pair[0], pair[1]
		got, want := add(a, b), a+b
		if got != want {
			t.Errorf("%d + %d = %d, want %d", a, b, got, want)
		}
	}
}

var result int64

func BenchmarkImplementation(b *testing.B) {
	b.ReportAllocs()
	x := int64(123)
	for i := 0; i < b.N; i++ {
		x = add(x, 17)
	}
	result = x
}
