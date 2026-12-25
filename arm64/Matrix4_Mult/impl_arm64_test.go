package tetra3d

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: Matrix4_Mult},
}

// TestPortAlias stores the product over one of the operands.
func TestPortAlias(t *testing.T) {
	golden.Require(t, impls)
	rng := golden.NewRand(2)
	for i := 0; i < 20; i++ {
		var a, b Matrix4
		for r := range a {
			golden.FillF32(rng, a[r][:], false)
			golden.FillF32(rng, b[r][:], false)
		}
		want, r, s := refMult(&a, &b), a, b
		matrix4Mult(&r, &r, &b)
		matrix4Mult(&s, &a, &s)
		if r != want || s != want {
			t.Fatalf("case %d: %v and %v, want %v", i, r, s, want)
		}
	}
}
