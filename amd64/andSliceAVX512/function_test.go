//go:build amd64 && !appengine

// Differential test of the AVX-512 andSliceAVX512 routine against a pure Go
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

var andSliceAVX512Sizes = []int{0, 1, 7, 31, 32, 33, 63, 64, 65, 95, 96, 1024, 1025}

func andRef(dst, a, b []uint64) {
	for i := range a {
		dst[i] = a[i] & b[i]
	}
}

func andSliceAVX512Inputs(n int) (a, b []uint64) {
	prng := rand.New(rand.NewSource(int64(n)))
	a, b = make([]uint64, n), make([]uint64, n)
	for i := range a {
		a[i] = prng.Uint64()
		b[i] = prng.Uint64()
	}
	return a, b
}

func TestAndSliceAVX512(t *testing.T) {
	for _, n := range andSliceAVX512Sizes {
		a, b := andSliceAVX512Inputs(n)
		want := make([]uint64, n)
		andRef(want, a, b)
		backing := make([]uint64, n+guardWords)
		for i := n; i < len(backing); i++ {
			backing[i] = guardValue
		}

		andSliceAVX512(backing[:n], a, b)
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

func TestAndSliceAVX512Alias(t *testing.T) {
	// The routine loads both sources before it stores, so dst may alias a or b.
	const n = 1024
	a, b := andSliceAVX512Inputs(n)
	want := make([]uint64, n)
	andRef(want, a, b)

	da, db := append([]uint64(nil), a...), append([]uint64(nil), b...)
	andSliceAVX512(da, da, b)
	for i := range want {
		if da[i] != want[i] {
			t.Fatalf("dst==a word %d: got %#x, want %#x", i, da[i], want[i])
		}
	}

	da, db = append([]uint64(nil), a...), append([]uint64(nil), b...)
	andSliceAVX512(db, a, db)
	for i := range want {
		if db[i] != want[i] {
			t.Fatalf("dst==b word %d: got %#x, want %#x", i, db[i], want[i])
		}
	}
}

func BenchmarkAndSliceAVX512(b *testing.B) {
	const n = 1024
	a, in := andSliceAVX512Inputs(n)
	dst := make([]uint64, n)
	b.SetBytes(n * 8)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		andSliceAVX512(dst, a, in)
	}
}
