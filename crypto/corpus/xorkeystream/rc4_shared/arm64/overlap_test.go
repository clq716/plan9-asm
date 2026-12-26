//go:build arm64 || plan9_record

package rc4

import (
	"fmt"
	"slices"
	"testing"

	"plan9asm/crypto/internal/golden"
)

// TestPortOverlap lets the output start before the input and overlap it.
func TestPortOverlap(t *testing.T) {
	rec := golden.Open(t, "overlap")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(41)
		for _, n := range []int{1, 5, 16, 63, 100, 256} {
			for k, d := range []int{1, 2, 3, 4, 5, 7, 8, 9, 15, 16, 17, 31, 40} {
				v := golden.Place[byte](k, d+n) // the output starts at v[0], the input at v[d]
				golden.Fill(rng, v)
				s, i, j := golden.New[[256]uint32](k), golden.New[uint8](k), golden.New[uint8](k)
				for x, y := range rng.Perm(256) {
					s[x] = uint32(y)
				}
				*i, *j = uint8(rng.Uint32()), uint8(rng.Uint32())
				ws, wi, wj := *s, *i, *j
				want := slices.Clone(v)
				goXOR(want[:n], v[d:], &ws, &wi, &wj)
				c := rec.Case(im.Name, fmt.Sprint("before", d), v, s[:], *i, *j)
				im.Fn(&v[0], &v[d], n, s, i, j)
				if *s != ws || *i != wi || *j != wj {
					t.Fatalf("%s n=%d d=%d: wrong state, i or j", im.Name, n, d)
				}
				if diff := golden.Diff(v, want); diff != "" {
					t.Fatalf("%s n=%d d=%d: %s", im.Name, n, d, diff)
				}
				c.Out(v, s[:], *i, *j)
			}
		}
	})
}
