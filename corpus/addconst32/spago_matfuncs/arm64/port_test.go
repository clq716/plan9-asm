//go:build arm64 || plan9_record

package matfuncs

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(c float32, x []float32, y []float32)

// refAdd is the documented loop.
func refAdd(c float32, x []float32, y []float32) {
	for i, v := range x {
		y[i] = v + c
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		special := []float32{0, float32(math.Copysign(0, -1)), 1, -1, float32(math.Inf(1)), float32(math.Inf(-1)), float32(math.NaN()), math.MaxFloat32, math.SmallestNonzeroFloat32}
		check := func(group string, constant float32, x, y []float32) {
			t.Helper()
			want := slices.Clone(y)
			refAdd(constant, x, want)
			c := rec.Case(im.Name, group, constant, x, y)
			im.Fn(constant, x, y)
			if d := golden.Diff(y, want); d != "" {
				t.Fatalf("%s %s n=%d: %s", im.Name, group, len(x), d)
			}
			c.Out(y)
		}
		aliased := func(group string, constant float32, x, y []float32) {
			t.Helper()
			want := slices.Clone(y)
			refAdd(constant, slices.Clone(x), want)
			c := rec.Case(im.Name, group, constant, y, x)
			im.Fn(constant, x, y)
			if d := golden.Diff(y, want); d != "" {
				t.Fatalf("%s %s n=%d: %s", im.Name, group, len(y), d)
			}
			c.Out(y)
		}
		for _, n := range golden.Lens(130, 255, 256, 257, 1000) {
			for k := 0; k < 8; k++ {
				ny := n // y may be longer than x
				switch k {
				case 4, 5:
					ny += 1 + n%7
				}
				x, y := golden.Place[float32](k, n), golden.Place[float32](k/2, ny)
				golden.FillF32(rng, x, k%4 == 3)
				golden.FillF32(rng, y, k%4 == 3)
				c := special[n%len(special)]
				if k%4 != 3 {
					c = float32(golden.Between(rng, -3, 3))
				}
				check(fmt.Sprint("n", n), c, x, y)
			}
		}
		// Distances to a 16-byte boundary, some originals align one operand first.
		for off := 0; off < 16; off++ {
			for _, n := range []int{1, 2, 3, 4, 5, 19, 50} {
				x, y := golden.Off[float32](off%4*4, n), golden.Off[float32](off/4*4, n)
				golden.FillF32(rng, x, false)
				golden.FillF32(rng, y, false)
				check(fmt.Sprint("off", off), float32(golden.Between(rng, -3, 3)), x, y)
			}
		}
		// The output may be the same slice as the input.
		for _, n := range []int{1, 2, 7, 8, 40, 77} {
			v := golden.Place[float32](n, n)
			golden.FillF32(rng, v, false)
			aliased("alias", float32(golden.Between(rng, -3, 3)), v, v)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{3, 7, 15, 16, 100, 1024, 65536} {
		x, y := make([]float32, n), make([]float32, n)
		golden.FillF32(golden.NewRand(1), x, false)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, 4*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(1.1, x, y)
			}
		})
		golden.Ref(b, "go", label, 4*n, func(N int) {
			for i := 0; i < N; i++ {
				refAdd(1.1, x, y)
			}
		})
	}
}
