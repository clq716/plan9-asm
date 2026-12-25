package f64

import (
	"math"
	"testing"

	"plan9asm/arm64/internal/golden"
)

// TestPortNaNBeta: beta*NaN is NaN, whereas the amd64 version leaves y unscaled
// (see nan_amd64_test.go).
func TestPortNaNBeta(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for m := 1; m < 6; m++ {
			for incY := 1; incY < 3; incY++ {
				a, x, y := make([]float64, 9*m), make([]float64, m), make([]float64, 9*incY)
				im.Fn(uintptr(m), 9, 1, a, 9, x, 1, math.NaN(), y, uintptr(incY))
				for j := 0; j < 9; j++ {
					if y[j*incY] == y[j*incY] {
						t.Fatalf("m=%d incY=%d: y[%d] = %v, want NaN", m, incY, j, y[j*incY])
					}
				}
			}
		}
	})
}
