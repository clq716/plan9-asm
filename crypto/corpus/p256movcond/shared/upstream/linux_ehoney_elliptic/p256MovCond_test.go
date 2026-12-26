package elliptic

import (
	"math/rand"
	"testing"
	"unsafe"
)

// supportAVX2 is referenced by the asm dispatch.
var supportAVX2 = true

type p256Point [96]byte

func TestP256MovCond(t *testing.T) {
	rng := rand.New(rand.NewSource(2837303))
	for i := 0; i < 32; i++ {
		var a, b p256Point
		rng.Read(a[:])
		rng.Read(b[:])
		for _, cond := range []int{0, 1, -1} {
			var res p256Point
			p256MovCond((*[12]uint64)(unsafe.Pointer(&res))[:], (*[12]uint64)(unsafe.Pointer(&a))[:], (*[12]uint64)(unsafe.Pointer(&b))[:], cond)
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
	var aa, bb, res p256Point
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p256MovCond((*[12]uint64)(unsafe.Pointer(&res))[:], (*[12]uint64)(unsafe.Pointer(&aa))[:], (*[12]uint64)(unsafe.Pointer(&bb))[:], i&1)
	}
}
