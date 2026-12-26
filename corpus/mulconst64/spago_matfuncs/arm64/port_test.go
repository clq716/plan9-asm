//go:build arm64 || plan9_record

package matfuncs

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(c float64, x []float64, y []float64)

// refMul is the documented loop.
func refMul(c float64, x []float64, y []float64) {
	for i, v := range x {
		y[i] = v * c
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		special := []float64{0, math.Copysign(0, -1), 1, -1, math.Inf(1), math.Inf(-1), math.NaN(), math.MaxFloat64, math.SmallestNonzeroFloat64}
		check := func(group string, constant float64, x, y []float64) {
			t.Helper()
			want := slices.Clone(y)
			refMul(constant, x, want)
			c := rec.Case(im.Name, group, constant, x, y)
			im.Fn(constant, x, y)
			if d := golden.Diff(y, want); d != "" {
				t.Fatalf("%s %s n=%d: %s", im.Name, group, len(x), d)
			}
			c.Out(y)
		}
		aliased := func(group string, constant float64, x, y []float64) {
			t.Helper()
			want := slices.Clone(y)
			refMul(constant, slices.Clone(x), want)
			c := rec.Case(im.Name, group, constant, y, x)
			im.Fn(constant, x, y)
			if d := golden.Diff(y, want); d != "" {
				t.Fatalf("%s %s n=%d: %s", im.Name, group, len(y), d)
			}
			c.Out(y)
		}
		for _, n := range golden.Lens(100, 255, 256, 257, 1000) {
			for k := 0; k < 8; k++ {
				ny := n // y may be longer than x
				switch k {
				case 4, 5:
					ny += 1 + n%7
				}
				x, y := golden.Place[float64](k, n), golden.Place[float64](k/2, ny)
				golden.FillF64(rng, x, k%4 == 3)
				golden.FillF64(rng, y, k%4 == 3)
				c := special[n%len(special)]
				if k%4 != 3 {
					c = golden.Between(rng, -3, 3)
				}
				check(fmt.Sprint("n", n), c, x, y)
			}
		}
		// Distances to a 16-byte boundary, some originals align one operand first.
		for off := 0; off < 16; off++ {
			for _, n := range []int{1, 2, 3, 4, 5, 19, 50} {
				x, y := golden.Off[float64](off%4*8, n), golden.Off[float64](off/4*8, n)
				golden.FillF64(rng, x, false)
				golden.FillF64(rng, y, false)
				check(fmt.Sprint("off", off), golden.Between(rng, -3, 3), x, y)
			}
		}
		// The output may be the same slice as the input.
		for _, n := range []int{1, 2, 7, 8, 40, 77} {
			v := golden.Place[float64](n, n)
			golden.FillF64(rng, v, false)
			aliased("alias", golden.Between(rng, -3, 3), v, v)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{3, 7, 8, 15, 50, 1024, 32768} {
		x, y := make([]float64, n), make([]float64, n)
		golden.FillF64(golden.NewRand(1), x, false)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, 8*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(1.1, x, y)
			}
		})
		golden.Ref(b, "go", label, 8*n, func(N int) {
			for i := 0; i < N; i++ {
				refMul(1.1, x, y)
			}
		})
	}
}
