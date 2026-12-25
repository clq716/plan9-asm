package kcp

import (
	"bytes"
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "neon+sve", Need: "asimd sve", Fn: xorbkd}}

// TestPortBytes covers the lengths for which the amd64 original runs out of
// bounds: below 8 and not a multiple of 4.
func TestPortBytes(t *testing.T) {
	golden.Require(t, impls)
	rng := golden.NewRand(2)
	for n := 0; n <= 300; n++ {
		for k := 0; k < 2; k++ {
			x := golden.Place[byte](k, n)
			golden.Fill(rng, x)
			want := bytes.Clone(x)
			refBkd(want)
			xorbkd(x)
			if d := golden.Diff(x, want); d != "" {
				t.Fatalf("n=%d: %s", n, d)
			}
		}
	}
}
