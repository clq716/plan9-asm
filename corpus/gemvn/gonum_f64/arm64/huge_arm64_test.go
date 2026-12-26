package f64

import (
	"math"
	"testing"
)

// TestPortHuge: the product 2e308 is not rounded before -1.5e308 is added (the original returns an infinity).
func TestPortHuge(t *testing.T) {
	y := []float64{0}
	impls[0].Fn(1, 3, 1, []float64{-1.5e308, 0, 0.2e308}, 3, []float64{1, 1, 10}, 1, 0, y, 1)
	if !(math.Abs(y[0]-0.5e308) < 1e294) {
		t.Fatalf("got %v, want 0.5e308", y[0])
	}
}

// TestPortPartial pins a consequence of the other grouping: with two accumulators
// per row two partial sums overflow with opposite signs, on amd64 the sum is 0.
func TestPortPartial(t *testing.T) {
	const m, n = 4, 8
	for incX := 1; incX < 3; incX++ {
		a, x, y := make([]float64, m*n), make([]float64, n*incX), make([]float64, m)
		for i := range m {
			for j, s := range []float64{1, -1, 1, -1} {
				a[i*n+2*j] = s * math.MaxFloat64
			}
		}
		for i := range x {
			x[i] = 1
		}
		impls[0].Fn(m, n, 1, a, n, x, uintptr(incX), 0, y, 1)
		for i := range y {
			if y[i] == y[i] {
				t.Fatalf("incX=%d: y[%d] = %v, want NaN", incX, i, y[i])
			}
		}
	}
}
