//go:build amd64 && !appengine

// Differential test of orCardSliceAVX512 against a pure Go reference: the
// word-wise OR plus the population count of the result.
package roaring

import (
	"math/bits"
	"math/rand"
	"testing"
)

const (
	guardWords = 8
	guardValue = 0xDEADBEEFDEADBEEF
)

var orcSizes = []int{0, 1, 7, 31, 32, 33, 63, 64, 65, 95, 96, 1024, 1025}

func orcInputs(n int) (a, b []uint64) {
	prng := rand.New(rand.NewSource(int64(n)))
	a, b = make([]uint64, n), make([]uint64, n)
	for i := range a {
		a[i] = prng.Uint64()
		b[i] = prng.Uint64()
	}
	return a, b
}

func TestOrCardSliceAVX512(t *testing.T) {
	for _, n := range orcSizes {
		a, b := orcInputs(n)
		dst := make([]uint64, n)
		card := orCardSliceAVX512(dst, a, b)
		want := uint64(0)
		for i := range a {
			w := a[i] | b[i]
			if dst[i] != w {
				t.Fatalf("n=%d: dst[%d] = %#x, want %#x", n, i, dst[i], w)
			}
			want += uint64(bits.OnesCount64(w))
		}
		if card != want {
			t.Fatalf("n=%d: cardinality %d, want %d", n, card, want)
		}
	}
}

func TestOrCardSliceAVX512Guard(t *testing.T) {
	for _, n := range orcSizes {
		a, b := orcInputs(n)
		buf := make([]uint64, n+guardWords)
		for i := range buf {
			buf[i] = guardValue
		}
		orCardSliceAVX512(buf[:n], a, b)
		for i := n; i < len(buf); i++ {
			if buf[i] != guardValue {
				t.Fatalf("n=%d: wrote %#x past the end at index %d", n, buf[i], i)
			}
		}
	}
}

func TestOrCardSliceAVX512Alias(t *testing.T) {
	for _, n := range orcSizes {
		a, b := orcInputs(n)
		want := make([]uint64, n)
		card := uint64(0)
		for i := range a {
			want[i] = a[i] | b[i]
			card += uint64(bits.OnesCount64(want[i]))
		}

		x := append([]uint64(nil), a...)
		if got := orCardSliceAVX512(x, x, b); got != card {
			t.Fatalf("n=%d dst==a: cardinality %d, want %d", n, got, card)
		}
		for i := range want {
			if x[i] != want[i] {
				t.Fatalf("n=%d dst==a: dst[%d] = %#x, want %#x", n, i, x[i], want[i])
			}
		}

		y := append([]uint64(nil), b...)
		if got := orCardSliceAVX512(y, a, y); got != card {
			t.Fatalf("n=%d dst==b: cardinality %d, want %d", n, got, card)
		}
		for i := range want {
			if y[i] != want[i] {
				t.Fatalf("n=%d dst==b: dst[%d] = %#x, want %#x", n, i, y[i], want[i])
			}
		}
	}
}

func TestOrCardSliceAVX512KnownWords(t *testing.T) {
	a := []uint64{0xff, 0x0f, 0}
	b := []uint64{0x0f, 0xff, 0xff}
	want := []uint64{0xff, 0xff, 0xff}
	dst := make([]uint64, len(a))
	if card := orCardSliceAVX512(dst, a, b); card != 24 {
		t.Fatalf("cardinality %d, want 24", card)
	}
	for i := range want {
		if dst[i] != want[i] {
			t.Fatalf("dst[%d] = %#x, want %#x", i, dst[i], want[i])
		}
	}
}

func BenchmarkOrCardSliceAVX512(b *testing.B) {
	a, c := orcInputs(1024)
	dst := make([]uint64, 1024)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		orCardSliceAVX512(dst, a, c)
	}
}
