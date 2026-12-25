package guard

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "sve", Need: "sve", Fn: expSubSVE}}

// TestPortLengths has all lengths, not only the multiples of 8 of the original.
func TestPortLengths(t *testing.T) {
	golden.Require(t, impls)
	rng := golden.NewRand(4)
	for n := 1; n <= 100; n++ {
		p := golden.Place[float32](n/2, n)
		mx, want := float32(golden.Between(rng, -4, 4)), make([]float32, n)
		for i := range p {
			p[i] = float32(golden.Between(rng, -90, 90))
			want[i] = refExpf(p[i] - mx)
		}
		impls[0].Fn(&p[0], n, mx, portTable())
		if d := golden.Diff(p, want); d != "" {
			t.Fatalf("n=%d: %s", n, d)
		}
	}
}
