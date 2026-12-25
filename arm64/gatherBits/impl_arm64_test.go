package sparse

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "sve", Need: "sve", Fn: gatherBitsSVE},
}

// TestPortShort covers what the original does not accept: fewer than eight elements.
func TestPortShort(t *testing.T) {
	golden.Require(t, impls)
	for _, off := range []int{0, 1, 8} {
		for n := 0; n < 8; n++ {
			gatherBitsSVE(golden.Place[byte](n, 0), portArray(golden.Place[byte](n, portSpan(n, off)), n, off))
		}
	}
}
