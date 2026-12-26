//go:build arm64 || plan9_record

package delta

import (
	"fmt"
	"slices"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

// TestPortOverlap lets lengths start at or before offsets and overlap them.
func TestPortOverlap(t *testing.T) {
	rec := golden.Open(t, "overlap")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(41)
		for _, n := range []int{1, 2, 3, 4, 5, 8, 15, 16, 17, 32, 33, 50, 64, 100} {
			for k, d := range []int{0, 1, 2, 3, 4, 5, 7, 8, 9, 15, 16, 17, 20, 40} {
				v := golden.Place[uint32](k, d+n+1) // lengths start at v[0], offsets at v[d]
				golden.Fill(rng, v)
				want := slices.Clone(v)
				for i := range n {
					want[i] = v[d+i+1] - v[d+i]
				}
				c := rec.Case(im.Name, fmt.Sprint("before", d), v)
				im.Fn(unsafe.Slice((*int32)(unsafe.Pointer(&v[0])), n), v[d:])
				if diff := golden.Diff(v, want); diff != "" {
					t.Fatalf("%s n=%d d=%d: %s", im.Name, n, d, diff)
				}
				c.Out(v)
			}
		}
	})
}
