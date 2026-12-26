//go:build plan9_record

package f64

import (
	"testing"

	"plan9asm/internal/golden"
)

// TestPortNegative records defects of the original. The first element for a
// negative stride should be (m-1)*|incX| elements after the start of x; the
// original multiplies the distance by the element size twice.
func TestPortNegative(t *testing.T) {
	const m, n = 3, 4
	x, y, a := golden.Buf[float64](8*m), []float64{1, 2, 3, 4}, make([]float64, m*n)
	for i := range x {
		x[i] = float64(i + 1)
	}
	minus1 := -1
	Ger(m, n, 1, x, uintptr(minus1), y, 1, a, n)
	for i := range m {
		for j := range n {
			if want := x[8*(m-1)-i] * y[j]; a[i*n+j] != want {
				t.Fatalf("incX=-1: a[%d][%d] = %v, the defect predicts %v", i, j, a[i*n+j], want)
			}
		}
	}
	// A negative incY returns without an update.
	a = make([]float64, m*n)
	Ger(m, n, 1, x, 1, y, uintptr(minus1), a, n)
	for i, v := range a {
		if v != 0 {
			t.Fatalf("incY=-1: a[%d] = %v, the defect predicts 0", i, v)
		}
	}
}
