//go:build plan9_record

package f64

import (
	"math"
	"testing"
)

// TestPortNaNBeta records a defect of the original: COMISD sets ZF for unordered
// operands, so that a NaN beta takes the branch for beta == 1 and y stays finite.
func TestPortNaNBeta(t *testing.T) {
	for incY := 1; incY < 3; incY++ {
		a, y := []float64{1, 2, 3}, []float64{5, 6, 7, 8, 9}
		want := append([]float64(nil), y...)
		GemvT(1, 3, 1, a, 3, []float64{10}, 1, math.NaN(), y, uintptr(incY))
		for j, v := range a {
			want[j*incY] += 10 * v
		}
		for j := range y {
			if y[j] != want[j] {
				t.Fatalf("incY=%d: y[%d] = %v, the defect predicts %v", incY, j, y[j], want[j])
			}
		}
	}
}
