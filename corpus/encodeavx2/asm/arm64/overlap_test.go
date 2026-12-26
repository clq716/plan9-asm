//go:build arm64 || plan9_record

package base64

import (
	"encoding/base64"
	"fmt"
	"slices"
	"testing"

	"plan9asm/internal/golden"
)

// TestPortOverlap lets dst overlap src: the characters end with the consumed bytes or before
// them. The bytes that are not consumed must survive.
func TestPortOverlap(t *testing.T) {
	rec := golden.Open(t, "overlap")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(41)
		for i, n := range []int{28, 32, 55, 56, 80, 100, 128, 152, 200, 300, 500} {
			for j, d := range []int{0, 1, 2, 7, 8, 9, 15, 16, 24, 32, 40, 64} {
				k := 12*i + j
				blocks := refBlocks(n)
				at := 8*blocks + d // dst starts at v[0], src at v[at]
				v := golden.Place[byte](k, at+n)
				golden.Fill(rng, v)
				alphabet := portAlphabets[k%3]
				lut := portLUT(k/2, alphabet)
				want := slices.Clone(v)
				base64.NewEncoding(alphabet).Encode(want, slices.Clone(v[at:at+24*blocks]))
				c := rec.Case(im.Name, fmt.Sprint("before", d), v, lut)
				w, r := im.Fn(v[:32*blocks], v[at:], lut)
				if diff := golden.Diff(v, want); diff != "" || w != 32*blocks || r != 24*blocks {
					t.Fatalf("%s n=%d d=%d: got %d, %d want %d, %d: %s", im.Name, n, d, w, r, 32*blocks, 24*blocks, diff)
				}
				c.Out(w, r, v)
			}
		}
	})
}
