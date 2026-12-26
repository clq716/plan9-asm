//go:build plan9_record

package f64

import (
	"math"
	"testing"
)

// TestPortHuge: the original rounds the product 2e308 to infinity before it adds -1.5e308.
func TestPortHuge(t *testing.T) {
	y := []float64{0}
	impls[0].Fn(1, 3, 1, []float64{-1.5e308, 0, 0.2e308}, 3, []float64{1, 1, 10}, 1, 0, y, 1)
	if !math.IsInf(y[0], 1) {
		t.Fatalf("got %v, want +Inf", y[0])
	}
}

// TestPortPartial: the partial sums of the original stay finite for this input,
// those of the arm64 version do not (see huge_arm64_test.go).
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
			if y[i] != 0 {
				t.Fatalf("incX=%d: y[%d] = %v, want 0", incX, i, y[i])
			}
		}
	}
}
