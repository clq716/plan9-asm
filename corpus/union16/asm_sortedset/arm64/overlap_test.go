//go:build arm64 || plan9_record

package sortedset

import (
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

// TestPortOverlap merges in place: dst starts len(b) bytes or more before a and len(a) bytes
// or more before b, the closest place at which no unread item is overwritten.
func TestPortOverlap(t *testing.T) {
	rec := golden.Open(t, "overlap")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(41)
		for i := range 600 {
			na, nb := 1+rng.IntN(12), 1+rng.IntN(12)
			d := i % 5 / 3 * (1 + rng.IntN(40)) // usually no more room than necessary
			var buf, a, b []byte
			switch i % 4 {
			case 0: // room, a, b
				buf = golden.Place[byte](i/4, 16*(nb+na+nb)+d)
				a, b = buf[16*nb+d:][:16*na], buf[16*(nb+na)+d:]
			case 1: // room, b, a
				buf = golden.Place[byte](i/4, 16*(na+nb+na)+d)
				b, a = buf[16*na+d:][:16*nb], buf[16*(na+nb)+d:]
			case 2: // room, a; b is somewhere else
				buf, b = golden.Place[byte](i/4, 16*(nb+na)+d), golden.Place[byte](i/8, 16*nb)
				a = buf[16*nb+d:]
			case 3: // room, b; a is somewhere else
				buf, a = golden.Place[byte](i/4, 16*(na+nb)+d), golden.Place[byte](i/8, 16*na)
				b = buf[16*na+d:]
			}
			golden.Fill(rng, buf)
			portSets(rng, a, b, i/4%4)
			want := append([]byte(nil), buf...)
			res := make([]byte, 16*(na+nb))
			wi, wj, wk := refSet(res, a, b)
			copy(want, res[:wk])
			c := rec.Case(im.Name, fmt.Sprint("n", na), buf, a, b, d)
			gi, gj, gk := im.Fn(buf[:16*(na+nb)], a, b)
			if gi != wi || gj != wj || gk != wk {
				t.Fatalf("%s i=%d: got %d %d %d want %d %d %d", im.Name, i, gi, gj, gk, wi, wj, wk)
			}
			if diff := golden.Diff(buf, want); diff != "" {
				t.Fatalf("%s i=%d a=%d b=%d d=%d: %s", im.Name, i, na, nb, d, diff)
			}
			c.Out(gi, gj, gk, buf)
		}
	})
}
