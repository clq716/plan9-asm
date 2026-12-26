package vecmath

import (
	"math"
	"testing"
)

func fillVec(a []float64, seed uint64) {
	for i := range a {
		seed = seed*6364136223846793005 + 1442695040888963407
		a[i] = float64(int64(seed>>11))/float64(1<<52) - 1.5
	}
}

func refSqDist(a, b []float64) float64 {
	var s float64
	for i := range a {
		d := a[i] - b[i]
		s += d * d
	}
	return s
}

func TestSquaredDistance64AVX2(t *testing.T) {
	for _, n := range []int{0, 1, 3, 4, 5, 16, 17, 33, 64} {
		a := make([]float64, n)
		b := make([]float64, n)
		fillVec(a, uint64(n)*0x9E3779B97F4A7C15+1)
		fillVec(b, uint64(n)*0xBF58476D1CE4E5B9+7)
		got := squaredDistance64AVX2(a, b)
		want := refSqDist(a, b)
		if math.Abs(got-want) > 1e-9*(math.Abs(want)+1) {
			t.Fatalf("n=%d: got %v, want %v", n, got, want)
		}
	}
	a := make([]float64, 24)
	fillVec(a, 99)
	if got := squaredDistance64AVX2(a, a); got != 0 {
		t.Fatalf("distance(a,a) = %v, want 0", got)
	}
}

func BenchmarkSquaredDistance64AVX2(b *testing.B) {
	a := make([]float64, 256)
	bb := make([]float64, 256)
	fillVec(a, 1)
	fillVec(bb, 2)
	b.SetBytes(8 * 256)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		squaredDistance64AVX2(a, bb)
	}
}
