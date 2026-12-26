//go:build arm64 || plan9_record

package sortedset

import (
	"fmt"
	"slices"
	"testing"

	"plan9asm/internal/golden"
)

// TestPortOverlap lets dst start before src, by one item or more, and overlap it.
func TestPortOverlap(t *testing.T) {
	rec := golden.Open(t, "overlap")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(41)
		for _, n := range []int{1, 2, 5, 8, 15, 16, 17, 33, 64, 100} {
			for k, d := range []int{4, 5, 8, 12, 16, 17, 20, 28, 32, 36, 60, 64, 68, 100, 128} {
				v := golden.Place[byte](k, d+n*portWidth) // the output starts at v[0], the input at v[d]
				golden.Fill(rng, v)
				mode := portModes[k%len(portModes)]
				portRuns(rng, v[d:], mode.p, mode.oneBit)
				want := slices.Clone(v)
				res := refDedupe(want, slices.Clone(v[d:]), portWidth)
				c := rec.Case(im.Name, fmt.Sprint("before", d), v)
				got := im.Fn(v[:n*portWidth], v[d:])
				if got != res {
					t.Fatalf("%s n=%d d=%d: got %d want %d", im.Name, n, d, got, res)
				}
				if diff := golden.Diff(v[:got], want[:res]); diff != "" {
					t.Fatalf("%s n=%d d=%d: %s", im.Name, n, d, diff)
				}
				c.Out(got, v[:got])
			}
		}
	})
}
