package math

import (
	"math"
	"testing"
)

var useFMA bool // Exercise the baseline path in the original assembly.

func Check(t *testing.T) {
	t.Helper()

	values := []float64{0, math.Copysign(0, -1), 1, -1, 1.5, -2.75, 13.125, 9, math.Inf(1), math.Inf(-1), math.NaN()}
	for _, x := range values {
		got, want := Exp(x), math.Exp(x)
		if !(math.Float64bits(got) == math.Float64bits(want) || math.IsNaN(got) && math.IsNaN(want) || math.Abs(got-want) <= 2e-15*math.Abs(want) && !math.IsInf(want, 0)) {
			t.Fatalf("input=%v got %g want %g", x, got, want)
		}
	}
}

func Measure(b *testing.B) {
	b.ReportAllocs()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Exp(1.875)
	}
}
