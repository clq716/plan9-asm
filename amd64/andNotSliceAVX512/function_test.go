//go:build amd64 && !appengine

// Differential test of the AVX-512 andNotSliceAVX512 routine against a pure Go
// reference, over the 32-word vector loop and the len%32 scalar tail.
package roaring

import (
	"math/rand"
	"testing"
)

const (
	guardWords = 8
	guardValue = 0xDEADBEEFDEADBEEF
)

var andNotSliceAVX512Sizes = []int{0, 1, 7, 31, 32, 33, 63, 64, 65, 95, 96, 1024, 1025}

func andNotRef(dst, a, b []uint64) {
	for i := range a {
		dst[i] = a[i] &^ b[i]
	}
}

func andNotSliceAVX512Inputs(n int) (a, b []uint64) {
	prng := rand.New(rand.NewSource(int64(n)))
	a, b = make([]uint64, n), make([]uint64, n)
	for i := range a {
		a[i] = prng.Uint64()
		b[i] = prng.Uint64()
	}
	return a, b
}

func TestAndNotSliceAVX512(t *testing.T) {
	for _, n := range andNotSliceAVX512Sizes {
		a, b := andNotSliceAVX512Inputs(n)
		want := make([]uint64, n)
		andNotRef(want, a, b)
		backing := make([]uint64, n+guardWords)
		for i := n; i < len(backing); i++ {
			backing[i] = guardValue
		}

		andNotSliceAVX512(backing[:n], a, b)
		for i := range want {
			if backing[i] != want[i] {
				t.Fatalf("n=%d word %d: got %#x, want %#x", n, i, backing[i], want[i])
			}
		}
		for i := n; i < len(backing); i++ {
			if backing[i] != guardValue {
				t.Fatalf("n=%d: wrote past dst at word %d", n, i)
			}
		}
	}
}

func TestAndNotSliceAVX512Alias(t *testing.T) {
	// The routine loads both sources before it stores, so dst may alias a or b.
	const n = 1024
	a, b := andNotSliceAVX512Inputs(n)
	want := make([]uint64, n)
	andNotRef(want, a, b)

	da, db := append([]uint64(nil), a...), append([]uint64(nil), b...)
	andNotSliceAVX512(da, da, b)
	for i := range want {
		if da[i] != want[i] {
			t.Fatalf("dst==a word %d: got %#x, want %#x", i, da[i], want[i])
		}
	}

	da, db = append([]uint64(nil), a...), append([]uint64(nil), b...)
	andNotSliceAVX512(db, a, db)
	for i := range want {
		if db[i] != want[i] {
			t.Fatalf("dst==b word %d: got %#x, want %#x", i, db[i], want[i])
		}
	}
}

func BenchmarkAndNotSliceAVX512(b *testing.B) {
	const n = 1024
	a, in := andNotSliceAVX512Inputs(n)
	dst := make([]uint64, n)
	b.SetBytes(n * 8)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		andNotSliceAVX512(dst, a, in)
	}
}
