package base58

import (
	"fmt"
	"testing"

	"plan9asm/arm64/internal/golden"
)

// TestPortOverlap lets dst start at every distance from the string at which the
// two share at least one byte.
func TestPortOverlap(t *testing.T) {
	golden.Require(t, impls)
	rng := golden.NewRand(7)
	for _, im := range impls {
		for k := 0; k < 600; k++ {
			n := portMin + k%(portMax-portMin+1)
			d := k%(portSize+n-1) - portSize + 1 // dst starts d bytes behind s
			buf := golden.Place[byte](k, max(d+portSize, n)-min(d, 0))
			golden.Fill(rng, buf)
			s, dst := buf[-min(d, 0):][:n], (*[portSize]byte)(buf[max(d, 0):])
			for i := range s {
				s[i] = portAlphabet[rng.IntN(58)]
			}
			if k%3 == 0 { // small enough to fit
				s[0], s[1] = '1', '1'
			}
			if k%7 == 6 {
				s[rng.IntN(n)] = 'l'
			}
			in := string(s)
			want := append([]byte(nil), buf...)
			code := refDecode([]byte(in), (*[portSize]byte)(want[max(d, 0):]))
			if got := im.Fn(&s[0], n, dst); got != code {
				t.Fatalf("%s n=%d distance=%d: code %d, want %d", im.Name, n, d, got, code)
			}
			if diff := golden.Diff(buf, want); diff != "" {
				t.Fatalf("%s: %s", fmt.Sprintf("%s n=%d distance=%d", im.Name, n, d), diff)
			}
		}
	}
}
