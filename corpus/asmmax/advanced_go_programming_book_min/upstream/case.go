package min

import (
	"testing"
)

func Check(t *testing.T) {
	t.Helper()

	for _, v := range [][2]int{{1, 2}, {4, -5}, {-5, 4}, {7, 7}, {0, 0}, {1 << 62, 1 << 62}} {
		a, b := v[0], v[1]
		if got, want := AsmMax(a, b), max(a, b); got != want {
			t.Fatalf("(%d,%d) = %d, want %d", a, b, got, want)
		}
	}

}

func Measure(b *testing.B) {
	b.ReportAllocs()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		AsmMax(i, 77)
	}
}
