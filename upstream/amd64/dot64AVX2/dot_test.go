package vecmath

import (
	"math/rand"
	"testing"
)

func refDot64(a, b []float64) float64 {
	sum := float64(0)
	for i := range a {
		sum += a[i] * b[i]
	}
	return sum
}

func TestDot64AVX2(t *testing.T) {
	rng := rand.New(rand.NewSource(464))
	for iter := 0; iter < 100; iter++ {
		n := 4 * (1 + rng.Intn(32))
		a := make([]float64, n)
		b := make([]float64, n)
		for i := range a {
			a[i] = float64(rng.Intn(9) - 4)
			b[i] = float64(rng.Intn(9) - 4)
		}
		got := dot64AVX2(a, b)
		want := refDot64(a, b)
		if got != want {
			t.Fatalf("iter %d n=%d: got %v want %v", iter, n, got, want)
		}
	}
	a := make([]float64, 64)
	b := make([]float64, 64)
	for i := range a {
		a[i] = 1
		b[i] = 1
	}
	if got := dot64AVX2(a, b); got != 64 {
		t.Fatalf("fixed: got %v want 64", got)
	}
}

func BenchmarkDot64AVX2(b *testing.B) {
	a := make([]float64, 4096)
	bv := make([]float64, 4096)
	rng := rand.New(rand.NewSource(465))
	for i := range a {
		a[i] = float64(rng.Intn(9) - 4)
		bv[i] = float64(rng.Intn(9) - 4)
	}
	b.SetBytes(8 * 4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dot64AVX2(a, bv)
	}
}
