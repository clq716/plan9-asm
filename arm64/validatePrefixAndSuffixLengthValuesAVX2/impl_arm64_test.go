package delta

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: validatePrefixAndSuffixLengthValuesNEON},
}

// TestPortLarge covers valid lengths for which the amd64 loop gives up with
// ok = false and zero totals because a 32-bit lane or a single length reaches
// 2^31. Its caller then repeats the check in Go; the arm64 result is exact.
func TestPortLarge(t *testing.T) {
	rng := golden.NewRand(2)
	for n := 1; n < 70; n++ {
		for k := 0; k < 6; k++ {
			prefix, suffix := golden.Place[int32](k, n), golden.Place[int32](k+1, n)
			last := uint32(0)
			for i := range suffix {
				prefix[i] = int32(min(last, 1<<31-1))
				suffix[i] = 1<<31 - 1 - int32(rng.Uint32()>>k<<k>>4)
				if k == 5 && i%3 == 0 {
					prefix[i] = 0
				}
				last = uint32(prefix[i]) + uint32(suffix[i])
			}
			wantP, wantS, wantOK := refValidate(prefix, suffix, 1<<62)
			p, s, ok := impls[0].Fn(prefix, suffix, 1<<62)
			if p != wantP || s != wantS || ok != wantOK || !ok {
				t.Fatalf("n=%d k=%d: got %d %d %v, want %d %d %v", n, k, p, s, ok, wantP, wantS, wantOK)
			}
		}
	}
	// A negative prefix after a length of at least 2^31 is not above that length
	// as an unsigned number, so only its sign gives it away.
	for _, n := range []int{8, 12, 24, 47} {
		for at := 1; at < n; at++ {
			for k := 0; k < 2; k++ {
				prefix, suffix := golden.Place[int32](k, n), golden.Place[int32](k+1, n)
				for i := range suffix {
					prefix[i], suffix[i] = 0, 1<<31-1
					if i > 0 {
						prefix[i] = 1<<31 - 1
					}
				}
				prefix[at] = -1<<31 + int32(at*k)
				suffix[at] = 0
				if at+1 < n {
					prefix[at+1] = 0
				}
				wantP, wantS, wantOK := refValidate(prefix, suffix, 1<<62)
				p, s, ok := impls[0].Fn(prefix, suffix, 1<<62)
				if p != wantP || s != wantS || ok || wantOK {
					t.Fatalf("n=%d at=%d: got %d %d %v, want %d %d %v", n, at, p, s, ok, wantP, wantS, wantOK)
				}
			}
		}
	}
}
