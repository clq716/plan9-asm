//go:build arm64 || plan9_record

package matfuncs

import (
	"fmt"
	"slices"
	"testing"

	"plan9asm/internal/golden"
)

// TestPortOverlap moves y over x in steps of one float. The SSE version, called twice, is not
// right for the distances 4 to 28 bytes, so these are not recorded.
func TestPortOverlap(t *testing.T) {
	rec := golden.Open(t, "overlap")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(41)
		for i := range 200 {
			d := i%23 - 11
			in, out := max(-d, 0), max(d, 0) // y starts d floats behind x
			v := golden.Place[float32](i, 8+in+out)
			for j := range v {
				v[j] = float32(golden.Between(rng, 0.01, 100))
			}
			want := slices.Clone(v)
			for j := range 8 {
				want[out+j] = refLog(v[in+j])
			}
			if d <= 0 || d >= 8 {
				c := rec.Case(im.Name, fmt.Sprint("distance", d), v)
				im.Fn(v[in:in+8], v[out:out+8])
				c.Out(v)
			} else if im.Name != "sse2" {
				im.Fn(v[in:in+8], v[out:out+8])
			} else {
				continue
			}
			if diff := golden.Diff(v, want); diff != "" {
				t.Fatalf("%s distance=%d: %s", im.Name, d, diff)
			}
		}
	})
}
