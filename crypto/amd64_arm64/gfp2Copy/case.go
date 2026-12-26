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

func Check(t *testing.T) {
	t.Helper()
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 64; i++ {
		a := sampleGfP2(rng)
		original := a
		var got gfP2

		gfp2Copy(&got, &a)
		if got != original || a != original {
			t.Fatalf("copy mismatch at case %d", i)
		}

	}
}
func Measure(b *testing.B) {
	rng := rand.New(rand.NewSource(1))
	a := sampleGfP2(rng)

	var out gfP2
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		gfp2Copy(&out, &a)
	}
}
