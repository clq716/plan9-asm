//go:build arm64 || plan9_record

package xxhash

import (
	"fmt"
	"slices"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

// TestPortOverlap lets h overlap v: the last digest ends with the last value or before it.
func TestPortOverlap(t *testing.T) {
	rec := golden.Open(t, "overlap")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(41)
		for _, n := range []int{1, 2, 3, 5, 8, 9, 16, 17, 31, 40, 64, 100, 131} {
			for k, d := range []int{0, 1, 2, 3, 4, 5, 7, 8, 16, 33} {
				// h is all[:n], v ends d words behind it.
				all := golden.Place[uint64](k, n+d)
				golden.Fill(rng, all)
				v := unsafe.Slice((*portKey)(unsafe.Pointer(&all[0])), 8*len(all))[8*(n+d)-n:]
				want := slices.Clone(all)
				refMultiSum(want[:n], slices.Clone(v))
				c := rec.Case(im.Name, fmt.Sprint("before", d), all)
				got := im.Fn(all[:n], v)
				if diff := golden.Diff(all, want); diff != "" || got != n {
					t.Fatalf("%s n=%d d=%d: returned %d, %s", im.Name, n, d, got, diff)
				}
				c.Out(got, all)
			}
		}
	})
}
