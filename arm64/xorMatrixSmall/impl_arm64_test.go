package xor

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "neon+sve", Need: "asimd sve sha3", Fn: matrixSVEsmall}}

// TestPortFew covers what the amd64 original cannot do: no or one source and an
// empty destination.
func TestPortFew(t *testing.T) {
	golden.Require(t, impls)
	rng := golden.NewRand(3)
	for _, n := range golden.Lens(140, 300, 600) {
		x, dst, old := golden.Place[byte](n, n), golden.Place[byte](n+1, n), make([]byte, n)
		golden.Fill(rng, x)
		copy(old, dst)
		matrixSVEsmall(dst, nil)
		if d := golden.Diff(dst, old); d != "" {
			t.Fatalf("no source, n=%d: %s", n, d)
		}
		// a second header that must not be used
		matrixSVEsmall(dst, [][]byte{x, old}[:1])
		if d := golden.Diff(dst, x); d != "" {
			t.Fatalf("one source, n=%d: %s", n, d)
		}
	}
	matrixSVEsmall(nil, [][]byte{{1}, {2}})
}
