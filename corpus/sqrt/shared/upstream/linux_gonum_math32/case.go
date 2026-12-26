package math32

import (
	"math"
	"testing"
)

func Check(t *testing.T) {
	t.Helper()

	values := []float64{0, math.Copysign(0, -1), 1, -1, 1.5, -2.75, 13.125, 9, math.Inf(1), math.Inf(-1), math.NaN()}
	for _, x := range values {
		got, want := float64(Sqrt(float32(x))), float64(float32(math.Sqrt(float64(float32(x)))))
		if !(math.Float64bits(got) == math.Float64bits(want) || math.IsNaN(got) && math.IsNaN(want)) {
			t.Fatalf("input=%v got %g want %g", x, got, want)
		}
	}
}

func Measure(b *testing.B) {
	b.ReportAllocs()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Sqrt(1.875)
	}
}
