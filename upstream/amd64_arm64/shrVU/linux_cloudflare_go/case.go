package big

import (
	"slices"
	"testing"
)

type Word uint

func reference(z, x []Word, s uint) Word {
	var c Word
	for i := len(x) - 1; i >= 0; i-- {
		z[i] = x[i]>>s | c
		c = x[i] << (64 - s)
	}
	return c
}

func Check(t *testing.T) {
	t.Helper()
	for _, n := range []int{0, 1, 2, 3, 4, 5, 7, 8, 9, 16, 31, 32, 33, 64} {
		for _, shift := range []uint{0, 1, 9, 63} {
			x, z := make([]Word, n), make([]Word, n)
			for i := range x {
				x[i] = ^Word(i)
				z[i] = Word(i + 9)
			}

			want := slices.Clone(z)
			wc := reference(want, x, shift)
			got := shrVU(z, x, shift)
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
	b.SetBytes(8 * n)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		shrVU(z, x, 9)
	}
}
