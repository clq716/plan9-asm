package casetransform

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

// TestPortLengths covers slices of different length: the shorter one decides.
// The amd64 original uses the longer one, see TestPortUpstreamDefect.
func TestPortLengths(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for m := 0; m < 200; m += 1 + m/20 {
			for n := 0; n < 200; n += 1 + n/20 {
				d, s := golden.Place[byte](m+n, m), golden.Place[byte](n/2, n)
				portFill(s, n, rng.Uint32)
				want := append([]byte(nil), d...)
				refToLowerASCII(want, s[:min(m, n)])
				im.Fn(d, s)
				if e := golden.Diff(d, want); e != "" {
					t.Fatalf("%s len(dst)=%d len(src)=%d: %s", im.Name, m, n, e)
				}
			}
		}
	})
}
