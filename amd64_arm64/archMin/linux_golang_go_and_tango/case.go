package math

import (
	"math"
	"testing"
)

func Check(t *testing.T) {
	t.Helper()

	if got := archMin(-2, 5); got != -2 {
		t.Fatalf("known input (-2,5): got %g, want -2", got)
	}
	values := []float64{0, math.Copysign(0, -1), 0.5, -0.5, 1, -1, 1.25, -1.5, 2, 9, 100, -31.5, math.Inf(1), math.Inf(-1), math.NaN()}
	for _, x := range values {
		for _, y := range values {
			got, want := archMin(x, y), math.Min(x, y)
			ok := math.Float64bits(got) == math.Float64bits(want) || math.IsNaN(got) && math.IsNaN(want)
			if !ok {
				t.Fatalf("args=%v got=%g want=%g", []float64{x, y}, got, want)
			}
		}
	}
}

func Measure(b *testing.B) {
	b.ReportAllocs()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		archMin(1.875, 2.25)
	}
}
