//go:build arm64 || plan9_record

package reedsolomon

import (
	"fmt"
	"slices"
	"testing"

	"plan9asm/internal/golden"
)

// TestPortOverlap lets the output start before the input and overlap it.
func TestPortOverlap(t *testing.T) {
	rec := golden.Open(t, "overlap")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(41)
		for _, n := range []int{7, 32, 64, 96, 128, 160, 224, 256, 300, 512} {
			for k, d := range []int{1, 2, 3, 7, 8, 9, 15, 16, 17, 31, 32, 33, 40, 63, 64, 65, 100, 127, 128, 130, 200} {
				v := golden.Place[byte](k, d+n) // the output starts at v[0], the input at v[d]
				golden.Fill(rng, v)
				low, high := golden.Place[byte](k, 16), golden.Place[byte](k/2, 16)
				golden.Fill(rng, low)
				golden.Fill(rng, high)
				want := slices.Clone(v)
				for i := range n &^ 31 {
					want[i] ^= low[v[d+i]&15] ^ high[v[d+i]>>4]
				}
				c := rec.Case(im.Name, fmt.Sprint("before", d), v, low, high)
				im.Fn(low, high, v[d:], v[:n])
				if diff := golden.Diff(v, want); diff != "" {
					t.Fatalf("%s n=%d d=%d: %s", im.Name, n, d, diff)
				}
				c.Out(v)
			}
		}
	})
}
