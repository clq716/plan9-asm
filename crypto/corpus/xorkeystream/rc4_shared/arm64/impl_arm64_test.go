package rc4

import (
	"math"
	"testing"

	"plan9asm/crypto/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "scalar", Fn: xorKeyStream},
}

// TestPortNothing passes pointers that cannot be read: nothing may be accessed.
func TestPortNothing(t *testing.T) {
	golden.Require(t, impls)
	for _, n := range []int{0, -1, -4, -5, -1 << 31, -1 << 32, math.MinInt + 1, math.MinInt} {
		xorKeyStream(nil, nil, n, nil, nil, nil)
	}
}
