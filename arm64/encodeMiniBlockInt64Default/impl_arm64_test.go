package delta

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Need: "asimd", Fn: encodeMiniBlockInt64Default},
}

// The port touches only the 4*w bytes of the result, the original up to 12 more.
func TestPortExact(t *testing.T) {
	rng := golden.NewRand(2)
	for w := 1; w <= 64; w++ {
		for k := 0; k < 8; k++ {
			dst, src := golden.Place[byte](k, 4*w), golden.New[[miniBlockSize]int64](k)
			want := portInput(rng, k, w, dst, src)
			encodeMiniBlockInt64Default(&dst[0], src, uint(w))
			if d := golden.Diff(dst, want); d != "" {
				t.Fatalf("w=%d k=%d: %s", w, k, d)
			}
		}
	}
}
