//go:build arm64 || plan9_record

package base64

import (
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

// TestPortOverlap lets the output start before the text and overlap it. The characters that
// are not consumed must survive.
func TestPortOverlap(t *testing.T) {
	rec := golden.Open(t, "overlap")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(41)
		for i, n := range []int{45, 77, 100, 140, 200, 332, 333, 350, 461, 600, 901} {
			for j, shift := range []int{1, 2, 7, 8, 9, 15, 16, 17, 31, 32, 40, 64, 100, 300} {
				k := 14*i + j
				v := golden.Place[byte](k, shift+n)
				golden.Fill(rng, v)
				src := portText(k, v[shift:], func() int { return rng.IntN(64) })
				if k%5 == 4 {
					src[rng.IntN(n)] = '='
				}
				alphabet := portAlphabets[k/2%len(portAlphabets)]
				out, consumed := refDecode(alphabet, src)
				rest := append([]byte(nil), src[consumed:]...)
				lut := portLUT(k/2, alphabet)
				c := rec.Case(im.Name, fmt.Sprint("shift", shift), v, lut)
				w, r := portInPlace(v[:n], src, lut)
				if w != len(out) || r != consumed {
					t.Fatalf("%s n=%d shift=%d: got %d, %d want %d, %d", im.Name, n, shift, w, r, len(out), consumed)
				}
				if d := golden.Diff(v[:w], out); d != "" {
					t.Fatalf("%s n=%d shift=%d: %s", im.Name, n, shift, d)
				}
				if d := golden.Diff(src[r:], rest); d != "" {
					t.Fatalf("%s n=%d shift=%d: characters behind the consumed ones: %s", im.Name, n, shift, d)
				}
				c.Out(w, r, v[:w], src[r:])
			}
		}
	})
}
