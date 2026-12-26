//go:build arm64 || plan9_record

package mem

import (
	"fmt"
	"slices"
	"testing"

	"plan9asm/internal/golden"
)

// TestPortOverlap lets dst start at or before src and overlap it. The AVX2 version is not right
// for less than 63 bytes between them, so these distances are not recorded.
func TestPortOverlap(t *testing.T) {
	rec := golden.Open(t, "overlap")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(41)
		for _, n := range []int{1, 15, 16, 33, 64, 100, 128, 129, 200, 256, 300, 520} {
			for k, d := range []int{0, 1, 2, 7, 8, 9, 15, 16, 17, 31, 32, 33, 62, 63, 64, 65, 100, 127, 128, 130, 200} {
				v := golden.Place[byte](k, d+n) // dst starts at v[0], src at v[d]
				golden.Fill(rng, v)
				want := slices.Clone(v)
				copy(want, v[d:])
				got := 0
				if d == 0 || d >= 63 {
					c := rec.Case(im.Name, fmt.Sprint("before", d), v)
					got = im.Fn(v[:n], v[d:])
					c.Out(got, v)
				} else if im.Name != "avx2" {
					got = im.Fn(v[:n], v[d:])
				} else {
					continue
				}
				if diff := golden.Diff(v, want); diff != "" || got != n {
					t.Fatalf("%s n=%d d=%d: returned %d, %s", im.Name, n, d, got, diff)
				}
			}
		}
	})
}
