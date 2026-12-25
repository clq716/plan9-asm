package base64

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "neon", Need: "asimd", Fn: decodeNEONURI}}

func init() { portInPlace = decodeNEONURI }

// TestPortShort covers the lengths that are invalid on amd64: nothing outside the
// slices is touched, and only a complete block is converted.
func TestPortShort(t *testing.T) {
	for n := 0; n < 45; n++ {
		want := 0
		src := golden.Place[byte](n, n)
		for i := range src {
			src[i] = 'A'
		}
		dst := golden.Place[byte](n, 32*want)
		if w, r := decodeNEONURI(dst, src, portLUT(0, portAlphabets[0])); w != 32*want || r != 24*want {
			t.Fatalf("n=%d: got %d, %d", n, w, r)
		}
	}
}
