package vecmath

import (
	"math/rand"
	"testing"
)

func refDot(a, b []float32) float32 {
	sum := float32(0)
	for i := range a {
		sum += a[i] * b[i]
	}
	return sum
}

func TestDotAVX2(t *testing.T) {
	// integer-valued inputs keep every product and partial sum exactly
	// representable in float32, so the summation order cannot change the result
	rng := rand.New(rand.NewSource(462))
	for iter := 0; iter < 100; iter++ {
		n := 8 * (1 + rng.Intn(32))
		a := make([]float32, n)
		b := make([]float32, n)
		for i := range a {
			a[i] = float32(rng.Intn(9) - 4)
			b[i] = float32(rng.Intn(9) - 4)
		}
		got := dotAVX2(a, b)
		want := refDot(a, b)
		if got != want {
			t.Fatalf("iter %d n=%d: got %v want %v", iter, n, got, want)
		}
	}
	// fixed vector: ones -> n
	a := make([]float32, 64)
	b := make([]float32, 64)
	for i := range a {
		a[i] = 1
		b[i] = 1
	}
	if got := dotAVX2(a, b); got != 64 {
		t.Fatalf("fixed: got %v want 64", got)
	}
}

func BenchmarkDotAVX2(b *testing.B) {
	a := make([]float32, 4096)
	bv := make([]float32, 4096)
	rng := rand.New(rand.NewSource(463))
	for i := range a {
		a[i] = float32(rng.Intn(9) - 4)
		bv[i] = float32(rng.Intn(9) - 4)
	}
	b.SetBytes(4 * 4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dotAVX2(a, bv)
	}
}
