//go:build arm64 || plan9_record

package f64

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(alpha float64, x []float64)

// refAdd is the documented loop.
func refAdd(alpha float64, x []float64) {
	for i := range x {
		x[i] += alpha
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		special := []float64{0, math.Copysign(0, -1), 1, -1, math.Inf(1), math.Inf(-1), math.NaN(), math.MaxFloat64, math.SmallestNonzeroFloat64}
		check := func(group string, alpha float64, x []float64) {
			t.Helper()
			want := slices.Clone(x)
			refAdd(alpha, want)
			c := rec.Case(im.Name, group, alpha, x)
			im.Fn(alpha, x)
			if d := golden.Diff(x, want); d != "" {
				t.Fatalf("%s %s n=%d: %s", im.Name, group, len(x), d)
			}
			c.Out(x)
		}
		for _, n := range golden.Lens(100, 255, 256, 257, 1000) {
			for k := 0; k < 8; k++ {
				x := golden.Place[float64](k, n)
				golden.FillF64(rng, x, k%4 == 3)
				alpha := special[n%len(special)]
				if k%4 != 3 {
					alpha = golden.Between(rng, -3, 3)
				}
				check(fmt.Sprint("n", n), alpha, x)
			}
		}
		// Distances to a 16-byte boundary, some originals align one operand first.
		for off := 0; off < 16; off++ {
			for _, n := range []int{1, 2, 3, 4, 5, 19, 50} {
				x := golden.Off[float64](off*8, n)
				golden.FillF64(rng, x, false)
				check(fmt.Sprint("off", off), golden.Between(rng, -3, 3), x)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{3, 7, 8, 15, 50, 1024, 32768} {
		x := make([]float64, n)
		golden.FillF64(golden.NewRand(1), x, false)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, 8*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(1e-9, x)
			}
		})
		golden.Ref(b, "go", label, 8*n, func(N int) {
			for i := 0; i < N; i++ {
				refAdd(1e-9, x)
			}
		})
	}
}
