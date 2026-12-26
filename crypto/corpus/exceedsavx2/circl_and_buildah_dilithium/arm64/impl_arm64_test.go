package dilithium

import (
	"testing"

	"plan9asm/crypto/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: exceedsNEON},
}

// TestPortLargeBounds covers bounds from 2^31. The amd64 version tests the sign of a wrapped
// difference and returns 1 if any absolute value is below bound-2^31. No coefficient can reach them.
func TestPortLargeBounds(t *testing.T) {
	rng := golden.NewRand(5)
	for k := 0; k < 64; k++ {
		p := golden.New[[256]uint32](k)
		for i := range p {
			p[i] = rng.Uint32N(refQ)
		}
		for _, bound := range []uint32{1 << 31, 1<<31 + 1, 1<<31 + refQ/2, 1<<32 - refQ, 1<<32 - 1, 1<<31 | rng.Uint32()} {
			if got := exceedsNEON(p, bound); got != 0 {
				t.Fatalf("bound %d: got %d", bound, got)
			}
		}
	}
}

// TestPortQ has the largest valid coefficient: q itself has the absolute value 0.
func TestPortQ(t *testing.T) {
	golden.Require(t, impls)
	for at := range 256 {
		p := golden.New[[256]uint32](at)
		for i := range p {
			p[i] = refQ
		}
		for _, bound := range []uint32{0, 1, 2, refQ / 2, refQ/2 + 1, refQ, 1 << 31} {
			for _, x := range []uint32{refQ, refQ - 1, 1} {
				p[at] = x
				if got, want := impls[0].Fn(p, bound), refOp(p, bound); got != want {
					t.Fatalf("%d at %d, bound %d: got %d want %d", x, at, bound, got, want)
				}
			}
			p[at] = refQ
		}
	}
}
