//go:build arm64 || plan9_record

package chacha20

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
		for _, n := range []int{64, 192, 320, 576, 704, 1152, 1280} {
			for k, shift := range []int{-575, -511, -300, -128, -65, -64, -63, -40, -16, -2, -1} {
				// The output starts at element out of v, the input at element in.
				out, in := max(shift, 0), max(-shift, 0)
				v := golden.Place[byte](k, n+out+in)
				golden.Fill(rng, v)
				s := golden.New[[16]uint32](k / 2 * 2) // the original needs 16-byte alignment
				golden.Fill(rng, s[:])
				want := slices.Clone(v)
				wantState := *s
				res := make([]byte, n)
				refBlocks(&wantState, v[in:in+n], res)
				copy(want[out:], res)
				c := rec.Case(im.Name, fmt.Sprint("shift", shift), v, s)
				im.Fn(&s[0], &v[in], &v[out], uint(n/64))
				if d := golden.Diff(v, want); d != "" {
					t.Fatalf("%s n=%d shift=%d: %s", im.Name, n, shift, d)
				}
				if *s != wantState {
					t.Fatalf("%s n=%d shift=%d: state %08x, want %08x", im.Name, n, shift, *s, wantState)
				}
				c.Out(v, s)
			}
		}
	})
}
