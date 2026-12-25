package f64

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

//go:noinline
func portQuotient(x, y []float64) []float64 {
	var dst [8]float64
	return DivTo(dst[:], x, y)
}

//go:noinline
func portOverwriteStack(n int) float64 {
	var a [64]float64
	for i := range a {
		a[i] = float64(n)
	}
	if n > 0 {
		a[n] += portOverwriteStack(n - 1)
	}
	return a[n] + a[63-n]
}

// TestPortResultEscapes returns the result of DivTo for a local array. With go:noescape
// the array stays in the stack frame of portQuotient and is overwritten.
func TestPortResultEscapes(t *testing.T) {
	golden.Require(t, impls)
	x, y := make([]float64, 8), make([]float64, 8)
	for i := range x {
		x[i], y[i] = float64(3*i), 2
	}
	got := portQuotient(x, y)
	portOverwriteStack(8)
	for i, v := range got {
		if want := x[i] / y[i]; v != want {
			t.Fatalf("element %d: got %v want %v", i, v, want)
		}
	}
}
