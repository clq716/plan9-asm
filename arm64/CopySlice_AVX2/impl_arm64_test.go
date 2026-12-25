package asmpkg

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Need: "asimd", Fn: CopySlice},
}

// TestPortAny covers what the original cannot do: any length, a shorter dst.
func TestPortAny(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(3)
		for _, n := range golden.Lens(270, 511, 512, 513, 1000, 5001) {
			for k := 0; k < 4; k++ {
				dn, sn := n, n
				if k == 2 {
					dn += 1 + rng.IntN(40)
				} else if k == 3 {
					sn += 1 + rng.IntN(40)
				}
				dst, src := golden.Place[byte](k, dn), golden.Place[byte](k/2+k, sn)
				golden.Fill(rng, dst)
				golden.Fill(rng, src)
				want := append([]byte(nil), dst...)
				refCopySlice(want, src)
				im.Fn(dst, src, rng.IntN(2*n+1))
				if d := golden.Diff(dst, want); d != "" {
					t.Fatalf("%s n=%d k=%d: %s", im.Name, n, k, d)
				}
			}
		}
	})
}

// TestPortForward checks an overlap with dst before src.
func TestPortForward(t *testing.T) {
	for n := 0; n < 300; n++ {
		for _, gap := range []int{0, 1, 15, 16, 31, 33, 64, 65, 200} {
			x := make([]byte, n+gap)
			for i := range x {
				x[i] = byte(i*7 + i>>8)
			}
			want := append([]byte(nil), x[gap:]...)
			CopySlice(x[:n], x[gap:], n)
			if d := golden.Diff(x[:n], want); d != "" {
				t.Fatalf("n=%d gap=%d: %s", n, gap, d)
			}
		}
	}
}
