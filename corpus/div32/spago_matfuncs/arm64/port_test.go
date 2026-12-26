//go:build arm64 || plan9_record

package matfuncs

import (
	"fmt"
	"slices"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(x1 []float32, x2 []float32, y []float32)

// refDiv is the documented loop.
func refDiv(x1 []float32, x2 []float32, y []float32) {
	for i := range x1 {
		y[i] = x1[i] / x2[i]
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		check := func(group string, x1, x2, y []float32) {
			t.Helper()
			want := slices.Clone(y)
			refDiv(x1, x2, want)
			c := rec.Case(im.Name, group, x1, x2, y)
			im.Fn(x1, x2, y)
			if d := golden.Diff(y, want); d != "" {
				t.Fatalf("%s %s n=%d: %s", im.Name, group, len(x1), d)
			}
			c.Out(y)
		}
		aliased := func(group string, x1, x2, y []float32) {
			t.Helper()
			want := slices.Clone(y)
			refDiv(slices.Clone(x1), slices.Clone(x2), want)
			c := rec.Case(im.Name, group, y, x1, x2)
			im.Fn(x1, x2, y)
			if d := golden.Diff(y, want); d != "" {
				t.Fatalf("%s %s n=%d: %s", im.Name, group, len(y), d)
			}
			c.Out(y)
		}
		for _, n := range golden.Lens(130, 255, 256, 257, 1000) {
			for k := 0; k < 8; k++ {
				nx, ny := n, n // x2 and y may be longer than x1
				switch k {
				case 4, 5:
					nx += 1 + n%7
				case 6, 7:
					ny += 1 + n%7
				}
				x1, x2, y := golden.Place[float32](k, n), golden.Place[float32](k/2, nx), golden.Place[float32](k/4, ny)
				golden.FillF32(rng, x1, k%4 == 3)
				golden.FillF32(rng, x2, k%4 == 3)
				golden.FillF32(rng, y, k%4 == 3)
				check(fmt.Sprint("n", n), x1, x2, y)
			}
		}
		// Distances to a 16-byte boundary, some originals align one operand first.
		for off := 0; off < 16; off++ {
			for _, n := range []int{1, 2, 3, 4, 5, 19, 50} {
				x1, x2, y := golden.Off[float32](off%4*4, n), golden.Off[float32](off/4*4, n), golden.Off[float32](off*3%8*4, n)
				golden.FillF32(rng, x1, false)
				golden.FillF32(rng, x2, false)
				golden.FillF32(rng, y, false)
				check(fmt.Sprint("off", off), x1, x2, y)
			}
		}
		// The output may be the same slice as an input.
		for _, n := range []int{1, 2, 7, 8, 40, 77} {
			for k, name := range []string{"y is x1", "y is x2", "all the same"} {
				v, w := golden.Place[float32](n+k, n), golden.Place[float32](n+k+1, n)
				golden.FillF32(rng, v, false)
				golden.FillF32(rng, w, false)
				switch k {
				case 0:
					aliased(name, v, w, v)
				case 1:
					aliased(name, w, v, v)
				case 2:
					aliased(name, v, v, v)
				}
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{3, 7, 15, 16, 100, 1024, 65536} {
		x1, x2, y := make([]float32, n), make([]float32, n), make([]float32, n)
		golden.FillF32(golden.NewRand(1), x1, false)
		golden.FillF32(golden.NewRand(2), x2, false)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, 4*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(x1, x2, y)
			}
		})
		golden.Ref(b, "go", label, 4*n, func(N int) {
			for i := 0; i < N; i++ {
				refDiv(x1, x2, y)
			}
		})
	}
}
