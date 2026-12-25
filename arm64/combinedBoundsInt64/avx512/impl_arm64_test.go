package parquet

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "sve", Need: "sve", Fn: combinedBoundsInt64SVE}}

// TestPortShort covers the lengths below 32, which amd64 does not support.
func TestPortShort(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		portSweep(t, im, nil, golden.Lens(31))
	})
}
