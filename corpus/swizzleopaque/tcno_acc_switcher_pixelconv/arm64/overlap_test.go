//go:build arm64 || plan9_record

package pixelconv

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
				// dst starts at v[0], src at v[d]; the non-temporal version needs an aligned dst.
				v := golden.Off[byte](64*(k%2), d+n)
				golden.Fill(rng, v)
				want := slices.Clone(v)
				refSwap(want[:n&^31], slices.Clone(v[d:d+n&^31]))
				c := rec.Case(im.Name, fmt.Sprint("before", d), v)
				im.Fn(v[:n], v[d:])
				if diff := golden.Diff(v, want); diff != "" {
					t.Fatalf("%s n=%d d=%d: %s", im.Name, n, d, diff)
				}
				c.Out(v)
			}
		}
	})
}
