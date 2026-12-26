package big

import (
	"math/bits"
	"slices"
	"testing"
)

type Word uint

var support_adx bool // Select the unextended branch of the original assembly.

func reference(z, x []Word, y Word) Word {
	var c uint
	for i, xv := range x {
		hi, lo := bits.Mul(uint(xv), uint(y))
		lo, bit := bits.Add(lo, c, 0)
		hi += bit
		lo, bit = bits.Add(lo, uint(z[i]), 0)
		hi += bit
		z[i], c = Word(lo), hi
	}
	return Word(c)
}

func Check(t *testing.T) {
	t.Helper()
	for _, n := range []int{0, 1, 2, 3, 4, 5, 7, 8, 9, 16, 31, 32, 33, 64} {
		x, z := make([]Word, n), make([]Word, n)
		for i := range x {
			x[i] = ^Word(i)
			z[i] = Word(i + 9)
		}

		want := slices.Clone(z)
		wc := reference(want, x, 17)
		got := addMulVVW(z, x, 17)
		if wc != got || !slices.Equal(z, want) {
			t.Fatalf("n=%d got %x carry=%x want %x carry=%x", n, z, got, want, wc)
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
		addMulVVW(z, x, 17)
	}
}
