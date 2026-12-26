//go:build plan9_record

package f32

import (
	"testing"

	"plan9asm/internal/golden"
)

// TestPortNegative records defects of the original. The first element for a
// negative stride should be (m-1)*|incX| elements after the start of x; the
// original multiplies the distance by the element size twice.
func TestPortNegative(t *testing.T) {
	const m, n = 3, 4
	x, y, a := golden.Buf[float32](4*m+1), []float32{1, 2, 3, 4}, make([]float32, m*n)
	for i := range x {
		x[i] = float32(i + 1)
	}
	minus1 := -1
	Ger(m, n, 1, x, uintptr(minus1), y, 1, a, n)
	for i := range m {
		for j := range n {
			if want := x[4*(m-1)-i] * y[j]; a[i*n+j] != want {
				t.Fatalf("incX=-1: a[%d][%d] = %v, the defect predicts %v", i, j, a[i*n+j], want)
			}
		}
	}
	// The same holds for incY.
	a = make([]float32, n)
	Ger(1, n, 1, []float32{1}, 1, x, uintptr(minus1), a, n)
	for j, v := range a {
		if want := x[4*(n-1)-j]; v != want {
			t.Fatalf("incY=-1: a[%d] = %v, the defect predicts %v", j, v, want)
		}
	}
}
