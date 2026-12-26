package math

import (
	"math"
	"testing"
)

func Check(t *testing.T) {
	t.Helper()

	if got := archFloor(-1.25); got != -2 {
		t.Fatalf("known input (-1.25): got %g, want -2", got)
	}
	values := []float64{0, math.Copysign(0, -1), 0.5, -0.5, 1, -1, 1.25, -1.5, 2, 9, 100, -31.5, math.Inf(1), math.Inf(-1), math.NaN()}
	for _, x := range values {

		got, want := archFloor(x), math.Floor(x)
		ok := math.Float64bits(got) == math.Float64bits(want) || math.IsNaN(got) && math.IsNaN(want)
		if !ok {
			t.Fatalf("args=%v got=%g want=%g", []float64{x}, got, want)
		}
	}
}

func Measure(b *testing.B) {
	b.ReportAllocs()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		archFloor(1.875)
	}
}
