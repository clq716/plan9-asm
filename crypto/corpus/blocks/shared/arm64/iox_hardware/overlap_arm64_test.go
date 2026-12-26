package hardware

import (
	"slices"
	"testing"

	"plan9asm/crypto/internal/golden"
)

// TestPortOverlap lets the output start before the input and overlap it; amd64 is not right for every distance.
func TestPortOverlap(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(41)
		for _, n := range []int{1, 63, 100, 192, 320, 500, 576, 700, 1152, 1300} {
			for k, shift := range []int{-575, -511, -300, -128, -65, -64, -63, -40, -16, -2, -1} {
				// The output starts at element out of v, the input at element in.
				out, in := max(shift, 0), max(-shift, 0)
				v := golden.Place[byte](k, n+out+in)
				golden.Fill(rng, v)
				s := golden.New[[16]uint32](k)
				golden.Fill(rng, s[:])
				want := slices.Clone(v)
				wantState := *s
				res := make([]byte, n)
				refBlocks(&wantState, v[in:in+n], res)
				copy(want[out:], res)
				im.Fn(s, v[in:in+n], v[out:out+n])
				if d := golden.Diff(v, want); d != "" {
					t.Fatalf("%s n=%d shift=%d: %s", im.Name, n, shift, d)
				}
				if *s != wantState {
					t.Fatalf("%s n=%d shift=%d: state %08x, want %08x", im.Name, n, shift, *s, wantState)
				}
			}
		}
	})
}
