package math

import (
	"math"
	"testing"
)

var useFMA bool // Select the non-FMA path for the archived Exp assembly.

func Check(t *testing.T) {
	t.Helper()

	if got := archExp(0); got != 1 {
		t.Fatalf("known input (0): got %g, want 1", got)
	}
	values := []float64{0, math.Copysign(0, -1), 0.5, -0.5, 1, -1, 1.25, -1.5, 2, 9, 100, -31.5, math.Inf(1), math.Inf(-1), math.NaN()}
	for _, x := range values {

		got, want := archExp(x), math.Exp(x)
		ok := math.Float64bits(got) == math.Float64bits(want) || math.IsNaN(got) && math.IsNaN(want)
		if want != 0 && !math.IsInf(want, 0) && math.Abs(got-want) <= 2e-15*math.Abs(want) {
			ok = true
		}
		if !ok {
			t.Fatalf("args=%v got=%g want=%g", []float64{x}, got, want)
		}
	}
}

func Measure(b *testing.B) {
	b.ReportAllocs()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		archExp(1.875)
	}
}
