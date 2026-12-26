//go:build arm64 || plan9_record

package salsa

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
		for _, n := range []int{1, 63, 100, 192, 256, 320, 500, 576, 700, 1152, 1300} {
			for k, shift := range []int{-575, -511, -300, -257, -256} {
				// The output starts at element out of v, the input at element in.
				out, in := max(shift, 0), max(-shift, 0)
				v := golden.Place[byte](k, n+out+in)
				golden.Fill(rng, v)
				nonce, key := golden.Place[byte](k, 16), golden.Place[byte](k/2, 32)
				golden.Fill(rng, nonce[:12])
				clear(nonce[12:]) // block counter below 1<<32
				golden.Fill(rng, key)
				want := slices.Clone(v)
				res := make([]byte, n)
				refXOR(res, v[in:in+n], nonce, key)
				copy(want[out:], res)
				c := rec.Case(im.Name, fmt.Sprint("shift", shift), v, nonce, key)
				im.Fn(&v[out], &v[in], uint64(n), &nonce[0], &key[0])
				if d := golden.Diff(v, want); d != "" {
					t.Fatalf("%s n=%d shift=%d: %s", im.Name, n, shift, d)
				}
				c.Out(v)
			}
		}
	})
}
