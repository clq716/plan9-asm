// Adapted from emmansun/gmsm/src/internal/sm9/bn256/diff_test.go.
package bn256

import (
	"math/rand"
	"testing"
)

type gfP [4]uint64

func sampleGfP(r *rand.Rand) gfP { return gfP{r.Uint64(), r.Uint64(), r.Uint64(), r.Uint64()} }

type gfP2 struct{ x, y gfP }

func sampleGfP2(r *rand.Rand) gfP2 { return gfP2{sampleGfP(r), sampleGfP(r)} }

type gfP4 struct{ x, y gfP2 }

func sampleGfP4(r *rand.Rand) gfP4 { return gfP4{sampleGfP2(r), sampleGfP2(r)} }

type gfP12 struct{ x, y, z gfP4 }

func sampleGfP12(r *rand.Rand) gfP12 { return gfP12{sampleGfP4(r), sampleGfP4(r), sampleGfP4(r)} }

func Check(t *testing.T) {
	t.Helper()
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 64; i++ {
		a := sampleGfP12(rng)
		original := a
		var got gfP12

		b := sampleGfP12(rng)
		other := b
		cond := i % 2
		want := a
		if cond == 0 {
			want = b
		}
		gfP12MovCond(&got, &a, &b, cond)
		if got != want || a != original || b != other {
			t.Fatalf("condition %d, mismatch at case %d", cond, i)
		}
		gfP12MovCond(&a, &a, &b, cond)
		if a != want {
			t.Fatalf("aliased destination, mismatch at case %d", i)
		}

	}
}
func Measure(b *testing.B) {
	rng := rand.New(rand.NewSource(1))
	a := sampleGfP12(rng)
	other := sampleGfP12(rng)
	var out gfP12
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		gfP12MovCond(&out, &a, &other, i&1)
	}
}
