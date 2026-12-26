//go:build !purego

// Test of sumVec(t, a, n): accumulates 8*n little-endian uint64 words from a
// into the eight lanes of t (lane j receives words j, j+8, j+16, ...).
package mamabear

import (
	"math/rand"
	"testing"
)

// Element mirrors the upstream mamabear element layout: one 64-bit limb.
type Element [1]uint64

// sumVecRef is the independent reference for the assembly contract:
// t[i] += sum of a[j] for j ≡ i (mod 8), j in [0, 8*n).
func sumVecRef(t *[8]uint64, a []Element, n uint64) {
	for j := uint64(0); j < 8*n; j++ {
		t[j%8] += a[j][0]
	}
}

func TestSumVec(t *testing.T) {
	rng := rand.New(rand.NewSource(20261223))
	for _, n := range []uint64{0, 1, 2, 7, 16} {
		var a []Element
		if n > 0 {
			a = make([]Element, 8*n)
			for i := range a {
				a[i][0] = rng.Uint64() // full range; uint64 wrap matches VPADDQ
			}
		}
		// Non-zero initial accumulators: the kernel adds to t[0..7] in place.
		init := [8]uint64{}
		for i := range init {
			init[i] = rng.Uint64()
		}
		want := init
		sumVecRef(&want, a, n)

		got := init
		var ap *Element
		if len(a) > 0 {
			ap = &a[0]
		}
		sumVec(&got[0], ap, n)
		for lane := 0; lane < 8; lane++ {
			if got[lane] != want[lane] {
				t.Fatalf("n=%d lane %d: got %d, want %d (got=%v want=%v)", n, lane, got[lane], want[lane], got, want)
			}
		}
	}
}

func BenchmarkSumVec(b *testing.B) {
	const n = 16
	a := make([]Element, 8*n)
	for i := range a {
		a[i][0] = uint64(i + 1)
	}
	var t [8]uint64
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sumVec(&t[0], &a[0], n)
	}
}
