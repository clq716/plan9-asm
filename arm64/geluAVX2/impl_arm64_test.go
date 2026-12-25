package guard

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "sve", Need: "sve", Fn: geluSVE}}

// TestPortLengths has all lengths, not only the multiples of 8 of the original,
// and bias and smooth equal to row.
func TestPortLengths(t *testing.T) {
	golden.Require(t, impls)
	rng := golden.NewRand(4)
	for n := 1; n <= 100; n++ {
		for same := range 4 {
			row, bias, smooth := golden.Place[float32](n/2, n), golden.Place[float32](n/2, n), golden.Place[float32](n/2, n)
			for i := range row {
				row[i] = float32(golden.Between(rng, -6, 6))
				bias[i] = float32(golden.Between(rng, -0.5, 0.5))
				smooth[i] = float32(golden.Between(rng, -2, 2))
			}
			if same&1 != 0 {
				bias = row
			}
			if same&2 != 0 {
				smooth = row
			}
			want := append([]float32(nil), row...)
			refRow(want, append([]float32(nil), bias...), append([]float32(nil), smooth...))
			impls[0].Fn(&row[0], &bias[0], &smooth[0], n, portTable())
			if d := golden.Diff(row, want); d != "" {
				t.Fatalf("n=%d same=%d: %s", n, same, d)
			}
		}
	}
}
