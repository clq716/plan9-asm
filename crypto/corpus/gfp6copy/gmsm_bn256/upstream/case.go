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

type gfP6 struct{ x, y, z gfP2 }

func sampleGfP6(r *rand.Rand) gfP6 { return gfP6{sampleGfP2(r), sampleGfP2(r), sampleGfP2(r)} }

func Check(t *testing.T) {
	t.Helper()
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 64; i++ {
		a := sampleGfP6(rng)
		original := a
		var got gfP6

		gfp6Copy(&got, &a)
		if got != original || a != original {
			t.Fatalf("copy mismatch at case %d", i)
		}

	}
}
func Measure(b *testing.B) {
	rng := rand.New(rand.NewSource(1))
	a := sampleGfP6(rng)

	var out gfP6
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		gfp6Copy(&out, &a)
	}
}
