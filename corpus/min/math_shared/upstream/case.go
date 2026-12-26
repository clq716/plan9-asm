package math

import (
	"math"
	"testing"
)

func Check(t *testing.T) {
	t.Helper()

	values := []float64{0, math.Copysign(0, -1), 1, -1, 1.5, -2.75, 13.125, 9, math.Inf(1), math.Inf(-1), math.NaN()}
	for _, x := range values {
		for _, y := range values {
			got, want := Min(x, y), math.Min(x, y)
			if !(math.Float64bits(got) == math.Float64bits(want) || math.IsNaN(got) && math.IsNaN(want)) {
				t.Fatalf("input=%v got %g want %g", []float64{x, y}, got, want)
			}
		}
	}
}

func Measure(b *testing.B) {
	b.ReportAllocs()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Min(1.875, 2.25)
	}
}
