package ascii

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "sve", Need: "sve", Fn: EqualFoldString}}

// TestPortStep calls the function twice in a row. The short call leaves 0 in
// the register that holds the step of the main loop, so a second call that did
// not set the step itself would read past the strings.
func TestPortStep(t *testing.T) {
	golden.Require(t, impls)
	for _, n := range []int{100, 150, 260} {
		for k := 0; k < 8; k++ {
			x, y := golden.Place[byte](k, n), golden.Place[byte](k, n)
			for i := range x {
				x[i], y[i] = 'k', 'K'
			}
			a, b := portString(x), portString(y)
			if !EqualFoldString(a[:5], b[:5]) || !EqualFoldString(a, b) {
				t.Fatalf("n=%d k=%d: equal strings were taken as different", n, k)
			}
		}
	}
}
