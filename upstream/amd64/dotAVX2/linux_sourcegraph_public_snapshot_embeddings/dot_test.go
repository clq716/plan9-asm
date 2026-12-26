package embeddings

import (
	"math/rand"
	"testing"
)

// upstream dot.go fallback: sum of a[i]*b[i] in groups of 4, signed bytes.
// VPDPBUSD treats the first operand as unsigned bytes, so the differential
// keeps a >= 0 where both interpretations agree.
func refDot(a, b []int8) int32 {
	sum := int32(0)
	for i := 0; i < len(a); i++ {
		sum += int32(a[i]) * int32(b[i])
	}
	return sum
}

func TestDotAVX2Embeddings(t *testing.T) {
	rng := rand.New(rand.NewSource(460))
	for iter := 0; iter < 100; iter++ {
		n := 64 * (1 + rng.Intn(4))
		a := make([]int8, n)
		b := make([]int8, n)
		for i := range a {
			a[i] = int8(rng.Intn(128))            // non-negative: VNNI is unsigned(a)*signed(b)
			b[i] = int8(rng.Intn(129) - 64)       // small magnitudes avoid saturation
		}
		got := dotAVX2(a, b)
		want := refDot(a, b)
		if got != want {
			t.Fatalf("iter %d: got %d want %d", iter, got, want)
		}
	}
	// fixed vector with known small values
	a := make([]int8, 64)
	b := make([]int8, 64)
	for i := range a {
		a[i] = 2
		b[i] = 3
	}
	if got := dotAVX2(a, b); got != 64*6 {
		t.Fatalf("fixed: got %d want %d", got, 64*6)
	}
}

func BenchmarkDotAVX2Embeddings(b *testing.B) {
	a := make([]int8, 4096)
	bv := make([]int8, 4096)
	rng := rand.New(rand.NewSource(461))
	for i := range a {
		a[i] = int8(rng.Intn(128))
		bv[i] = int8(rng.Intn(129) - 64)
	}
	b.SetBytes(4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dotAVX2(a, bv)
	}
}
