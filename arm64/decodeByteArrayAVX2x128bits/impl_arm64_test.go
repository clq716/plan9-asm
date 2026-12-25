package delta

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon+sve", Need: "sve", Fn: decodeByteArraySVEx128bits},
}

// TestPortLongValues has values of more than 32 bytes. The upstream caller only checks that a
// prefix fits into the value before it and that src holds all suffixes, so a corrupt file
// can contain them. Old contents of dst must not show up in the result, as they do with
// the amd64 original, and nothing outside src and dst may be touched.
func TestPortLongValues(t *testing.T) {
	golden.Require(t, impls)
	rng := golden.NewRand(2)
	for i := range 200 {
		n := 1 + rng.IntN(60)
		prefix, suffix := golden.Buf[int32](n), golden.Buf[int32](n)
		last, ns, nd := int32(0), 0, 0
		for k := range suffix {
			switch rng.IntN(4) {
			case 0: // the longest prefix
				prefix[k] = last
			case 1:
				prefix[k] = rng.Int32N(last + 1)
			case 2:
				prefix[k] = min(last, 16)
			default:
				prefix[k] = 0
			}
			suffix[k] = []int32{0, 16 - min(prefix[k], 16), rng.Int32N(33), 33 + rng.Int32N(200)}[rng.IntN(4)]
			if i%2 == 1 && rng.IntN(16) != 0 { // mostly groups of 16-byte values
				prefix[k] = min(prefix[k], 16)
				suffix[k] = 16 - prefix[k]
			}
			last = prefix[k] + suffix[k]
			ns += int(suffix[k])
			nd += int(last)
		}
		src := golden.Place[byte](i, ns)
		golden.Fill(rng, src)
		dst := golden.Place[byte](i/2, nd+i%2*16)
		golden.Fill(rng, dst)
		behind := append([]byte(nil), dst[nd:]...)
		want := make([]byte, nd)
		refDecode(want, src, prefix, suffix)
		if got := impls[0].Fn(dst, src, prefix, suffix); got != nd {
			t.Fatalf("returned %d, want %d\nprefix %v\nsuffix %v", got, nd, prefix, suffix)
		}
		if d := golden.Diff(dst[:nd], want); d != "" {
			t.Fatalf("%s\nprefix %v\nsuffix %v", d, prefix, suffix)
		}
		if d := golden.Diff(dst[nd:], behind); d != "" {
			t.Fatalf("written behind the values: %s\nprefix %v\nsuffix %v", d, prefix, suffix)
		}
	}
}
