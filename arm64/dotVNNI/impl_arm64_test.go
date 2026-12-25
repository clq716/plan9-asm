package embeddings

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "neon", Need: "asimddp", Fn: dotNEON64}}

// TestPortRemainder uses lengths that are not valid on amd64.
func TestPortRemainder(t *testing.T) {
	golden.Require(t, impls)
	rng := golden.NewRand(2)
	for n := range 200 {
		a, b := golden.Place[int8](n, n), golden.Place[int8](n+1, n)
		golden.Fill(rng, a)
		golden.Fill(rng, b)
		if got, want := dotNEON64(a, b), refDot(a, b); got != want {
			t.Fatalf("n=%d: got %d want %d", n, got, want)
		}
	}
}
