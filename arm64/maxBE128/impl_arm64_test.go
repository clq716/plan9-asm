package parquet

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "arm64", Fn: maxBE128},
}

// TestPortAllBytes compares all 16 bytes and checks that the first of several
// equal values is returned. The AVX-512 path of the original does neither.
func TestPortAllBytes(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(9)
		for _, n := range portLens {
			for k := 0; k < portKinds; k++ {
				d := golden.Place[[16]byte](k, n)
				portFill(rng, d, k)
				want := refBest(d)
				if got := im.Fn(d); &got[0] != &d[want][0] || len(got) != 16 {
					t.Fatalf("%s n=%d k=%d: got %x, want %x at %d", im.Name, n, k, got, d[want], want)
				}
			}
		}
	})
}
