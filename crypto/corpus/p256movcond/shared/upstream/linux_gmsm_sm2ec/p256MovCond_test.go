package sm2ec

import (
	"math/rand"
	"testing"
)

// supportAVX2 is referenced by the asm dispatch.
var supportAVX2 = true

type SM2P256Point [96]byte

func TestP256MovCond(t *testing.T) {
	rng := rand.New(rand.NewSource(2837303))
	for i := 0; i < 32; i++ {
		var a, b SM2P256Point
		rng.Read(a[:])
		rng.Read(b[:])
		for _, cond := range []int{0, 1, -1} {
			var res SM2P256Point
			p256MovCond(&res, &a, &b, cond)
			want := a
			if cond == 0 {
				want = b
			}
			if res != want {
				t.Fatalf("case %d cond %d: got %x want %x", i, cond, res, want)
			}
		}
	}
}

func BenchmarkP256MovCond(b *testing.B) {
	var aa, bb, res SM2P256Point
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p256MovCond(&res, &aa, &bb, i&1)
	}
}
