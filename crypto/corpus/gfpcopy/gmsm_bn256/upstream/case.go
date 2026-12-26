// Adapted from emmansun/gmsm/src/internal/sm9/bn256/diff_test.go.
package bn256

import (
	"math/rand"
	"testing"
)

type gfP [4]uint64

func sampleGfP(r *rand.Rand) gfP { return gfP{r.Uint64(), r.Uint64(), r.Uint64(), r.Uint64()} }

func Check(t *testing.T) {
	t.Helper()
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 64; i++ {
		a := sampleGfP(rng)
		original := a
		var got gfP

		gfpCopy(&got, &a)
		if got != original || a != original {
			t.Fatalf("copy mismatch at case %d", i)
		}

	}
}
func Measure(b *testing.B) {
	rng := rand.New(rand.NewSource(1))
	a := sampleGfP(rng)

	var out gfP
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		gfpCopy(&out, &a)
	}
}
