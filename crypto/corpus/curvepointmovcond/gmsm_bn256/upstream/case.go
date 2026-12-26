// Adapted from emmansun/gmsm/src/internal/sm9/bn256/diff_test.go.
package bn256

import (
	"math/rand"
	"testing"
)

type gfP [4]uint64

func sampleGfP(r *rand.Rand) gfP { return gfP{r.Uint64(), r.Uint64(), r.Uint64(), r.Uint64()} }

type curvePoint struct{ x, y, z, t gfP }

func sampleCurvePoint(r *rand.Rand) curvePoint {
	return curvePoint{sampleGfP(r), sampleGfP(r), sampleGfP(r), sampleGfP(r)}
}

func Check(t *testing.T) {
	t.Helper()
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 64; i++ {
		a := sampleCurvePoint(rng)
		original := a
		var got curvePoint

		b := sampleCurvePoint(rng)
		other := b
		cond := i % 2
		want := a
		if cond == 0 {
			want = b
		}
		curvePointMovCond(&got, &a, &b, cond)
		if got != want || a != original || b != other {
			t.Fatalf("condition %d, mismatch at case %d", cond, i)
		}
		curvePointMovCond(&a, &a, &b, cond)
		if a != want {
			t.Fatalf("aliased destination, mismatch at case %d", i)
		}

	}
}
func Measure(b *testing.B) {
	rng := rand.New(rand.NewSource(1))
	a := sampleCurvePoint(rng)
	other := sampleCurvePoint(rng)
	var out curvePoint
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		curvePointMovCond(&out, &a, &other, i&1)
	}
}
