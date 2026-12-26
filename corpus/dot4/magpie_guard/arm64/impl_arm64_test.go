package guard

import (
	"testing"

	"plan9asm/corpus/dot4/magpie_guard/arm64/upstream"
	"plan9asm/internal/golden"
)

var impls = []golden.Impl[portImpl]{{Name: "neon", Need: "asimddp", Fn: portImpl{dot4NEON, 16}}}

func init() { portOther = upstream.Dot4 }

// TestPortRemainder uses lengths that are not valid on amd64.
func TestPortRemainder(t *testing.T) {
	golden.Require(t, impls)
	rng := golden.NewRand(2)
	for k := 1; k < 100; k++ {
		a, b := golden.Place[int8](k, k), golden.Place[int8](k+1, 4*k)
		golden.Fill(rng, a)
		golden.Fill(rng, b)
		var got, want [4]int32
		dot4NEON(&a[0], &b[0], k, &got)
		if refDot4(a, b, k&^15, &want); got != want {
			t.Fatalf("k=%d: got %v want %v", k, got, want)
		}
	}
}
