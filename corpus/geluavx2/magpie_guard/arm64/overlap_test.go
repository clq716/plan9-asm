//go:build arm64 || plan9_record

package guard

import (
	"fmt"
	"slices"
	"testing"

	"plan9asm/internal/golden"
)

// TestPortOverlap lets row start before bias or smooth or both and overlap them.
func TestPortOverlap(t *testing.T) {
	rec := golden.Open(t, "overlap")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(41)
		for _, n := range []int{8, 16, 29, 48, 96} {
			for k, d := range []int{1, 3, 7, 8, 9, 16, 23, 32} {
				v := golden.Place[float32](k, d+n) // the output starts at v[0], an input at v[d]
				for i := range v {
					v[i] = float32(golden.Between(rng, -3, 3))
				}
				w := golden.Place[float32](k/2, n)
				for i := range w {
					w[i] = float32(golden.Between(rng, -3, 3))
				}
				b, s := v[d:], w
				switch (k + n) % 3 {
				case 1:
					b, s = s, b
				case 2: // both inputs overlap row
					s = v[d/2 : d/2+n]
				}
				table := portTable()
				want := slices.Clone(v)
				refRow(want[:n], b, s)
				if n%8 == 0 {
					c := rec.Case(im.Name, fmt.Sprint("before", d), v, w, table)
					im.Fn(&v[0], &b[0], &s[0], n, table)
					c.Out(v)
				} else if im.Name != "avx2" { // which needs a multiple of 8
					im.Fn(&v[0], &b[0], &s[0], n, table)
				} else {
					continue
				}
				if diff := golden.Diff(v, want); diff != "" {
					t.Fatalf("%s n=%d d=%d: %s", im.Name, n, d, diff)
				}
			}
		}
	})
}
