//go:build arm64 || plan9_record

package vector

import (
	"fmt"
	"slices"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

// TestPortOverlap lets the output start at or before the input and overlap it.
func TestPortOverlap(t *testing.T) {
	rec := golden.Open(t, "overlap")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(41)
		for _, n := range []int{1, 3, 4, 7, 8, 15, 16, 17, 33, 64, 100} {
			for k, d := range []int{0, 1, 2, 3, 4, 5, 7, 8, 9, 12, 15, 16, 17, 31, 40, 64} {
				at := (d + 3) / 4 // the output starts d bytes before the input v[at:]
				v := golden.Place[float32](k, at+n)
				copy(v, portSrc(rng, 1, at+n))
				all := unsafe.Slice((*uint8)(unsafe.Pointer(&v[0])), 4*len(v))
				dst := all[4*at-d:]
				want := slices.Clone(all)
				for i, m := range refCover(v[at:]) {
					want[4*at-d+i] = uint8(((uint32(dst[i])*0x101*(0xffff-m))/0xffff + m) >> 8)
				}
				c := rec.Case(im.Name, fmt.Sprint("before", d), all)
				im.Fn(dst[:n], v[at:])
				if diff := golden.Diff(all, want); diff != "" {
					t.Fatalf("%s n=%d d=%d: %s", im.Name, n, d, diff)
				}
				c.Out(all)
			}
		}
	})
}
