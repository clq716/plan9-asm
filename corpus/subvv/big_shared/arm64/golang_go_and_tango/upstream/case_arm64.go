package big

import (
	"math/bits"
	"slices"
	"testing"
)

type Word uint

func reference(z, x []Word, y []Word) Word {
	var c uint
	for i, xv := range x {
		result, next := bits.Sub(uint(xv), uint(y[i]), c)
		z[i], c = Word(result), next
	}
	return Word(c)
}

func Check(t *testing.T) {
	t.Helper()
	for _, pattern := range []Word{0, 1, ^Word(0)} {
		for _, n := range []int{0, 1, 2, 3, 4, 5, 7, 8, 9, 16, 31, 32, 33, 64} {
			x, z := make([]Word, n), make([]Word, n)
			for i := range x {
				x[i] = pattern
				z[i] = Word(i + 9)
			}
			y := make([]Word, n)
			for i := range y {
				y[i] = Word(7*i + 3)
			}

			want := slices.Clone(z)
			wc := reference(want, x, y)
			got := subVV(z, x, y)
			if wc != got || !slices.Equal(z, want) {
				t.Fatalf("n=%d got %x carry=%x want %x carry=%x", n, z, got, want, wc)
			}
		}
	}

}
func Measure(b *testing.B) {
	b.ReportAllocs()
	const n = 32
	x, z := make([]Word, n), make([]Word, n)
	for i := range x {
		x[i] = ^Word(i)
		z[i] = Word(i + 9)
	}
	y := make([]Word, n)
	for i := range y {
		y[i] = Word(7*i + 3)
	}
	b.SetBytes(8 * n)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		subVV(z, x, y)
	}
}
