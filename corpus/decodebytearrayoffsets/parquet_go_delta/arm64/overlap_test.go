//go:build arm64 || plan9_record

package delta

import (
	"fmt"
	"slices"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

// TestPortOverlap lets offsets start before one or both inputs, by one item or more, and overlap
// them.
func TestPortOverlap(t *testing.T) {
	rec := golden.Open(t, "overlap")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(41)
		for _, n := range []int{1, 2, 3, 4, 5, 8, 15, 16, 17, 32, 33, 50, 64, 100} {
			for k, d := range []int{1, 2, 3, 4, 5, 7, 8, 9, 15, 16, 17, 20, 40} {
				v := golden.Place[uint32](k, d+n) // offsets start at v[0], an input at v[d]
				golden.Fill(rng, v)
				w := golden.Place[int32](k/2, n)
				golden.Fill(rng, w)
				all := unsafe.Slice((*int32)(unsafe.Pointer(&v[0])), len(v))
				prefix, suffix := all[d:d+n], w
				switch (k + n) % 3 {
				case 1:
					prefix, suffix = suffix, prefix
				case 2:
					suffix = all[(d+1)/2:][:n]
				}
				want := slices.Clone(v)
				refOffsets(want[:n+1], slices.Clone(prefix), slices.Clone(suffix))
				c := rec.Case(im.Name, fmt.Sprint("before", d), v, w)
				im.Fn(v[:n+1], prefix, suffix)
				if diff := golden.Diff(v, want); diff != "" {
					t.Fatalf("%s n=%d d=%d: %s", im.Name, n, d, diff)
				}
				c.Out(v)
			}
		}
	})
}
