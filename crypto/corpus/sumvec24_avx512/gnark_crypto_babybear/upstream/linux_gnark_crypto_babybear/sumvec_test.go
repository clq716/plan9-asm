//go:build !purego

// Test of sumVec24_AVX512(t, a): sums the 24 consecutive little-endian uint32
// words at a (zero-extended to 64 bits) into *t.
package babybear

import (
	"math/rand"
	"testing"
)

type Element [24]uint32

func TestSumVec24AVX512(t *testing.T) {
	prng := rand.New(rand.NewSource(58))
	for iter := 0; iter < 8; iter++ {
		var a Element
		var want uint64
		for i := range a {
			v := uint32(prng.Intn(0xffff))
			a[i] = v
			want += uint64(v)
		}
		var got uint64
		sumVec24_AVX512(&got, &a)
		if got != want {
			t.Fatalf("iter %d: got %d, want %d", iter, got, want)
		}
	}
	var a Element
	for i := range a {
		a[i] = 1
	}
	var got uint64
	sumVec24_AVX512(&got, &a)
	if got != 24 {
		t.Fatalf("ones: got %d, want 24", got)
	}
}

func BenchmarkSumVec24AVX512(b *testing.B) {
	var a Element
	var got uint64
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sumVec24_AVX512(&got, &a)
	}
}
