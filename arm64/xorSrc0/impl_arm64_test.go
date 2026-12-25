package xor

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "neon+sve", Need: "asimd sve", Fn: xorSrc0}}

// TestPortUnaligned covers alignments of src1 that fault on amd64, and puts its
// end next to an inaccessible page for every length.
func TestPortUnaligned(t *testing.T) {
	golden.Require(t, impls)
	rng := golden.NewRand(3)
	for n := 0; n <= 260; n++ {
		dst, want := golden.Buf[byte](n), make([]byte, n)
		x := golden.Off[byte](n%7, n)
		for _, y := range [][]byte{golden.Buf[byte](n), golden.Off[byte](1+n%15, n)} {
			golden.Fill(rng, x)
			golden.Fill(rng, y)
			refXor(want, x, y)
			xorSrc0(dst, x, y)
			if d := golden.Diff(dst, want); d != "" {
				t.Fatalf("n=%d: %s", n, d)
			}
		}
	}
}
