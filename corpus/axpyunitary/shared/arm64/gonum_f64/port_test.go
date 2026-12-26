//go:build arm64 || plan9_record

package f64

import (
	"fmt"
	"math"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(float64, []float64, []float64)

// refAxpy is the documented loop. The conversion keeps the compiler from
// fusing the product and the sum on arm64.
func refAxpy(alpha float64, x, y []float64) {
	for i := range min(len(x), len(y)) {
		y[i] = float64(alpha*x[i]) + y[i]
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		special := []float64{0, float64(math.Copysign(0, -1)), 1, -1, float64(math.Inf(1)), float64(math.NaN()), math.MaxFloat64, math.SmallestNonzeroFloat64}
		check := func(group string, alpha float64, x, y []float64) {
			t.Helper()
			want := append([]float64(nil), y...)
			refAxpy(alpha, x, want)
			c := rec.Case(im.Name, group, alpha, x, y)
			im.Fn(alpha, x, y)
			if d := golden.Diff(y, want); d != "" {
				t.Fatalf("%s %s alpha=%v len(x)=%d: %s", im.Name, group, alpha, len(x), d)
			}
			c.Out(y)
		}
		for _, n := range golden.Lens(100, 255, 256, 257, 1000, 4096) {
			for k := 0; k < 8; k++ {
				// The slice that is longer than n must be ignored beyond n.
				nx, ny := n, n
				switch k {
				case 4, 5:
					nx += 1 + n%37
				case 6, 7:
					ny += 1 + n%37
				}
				x, y := golden.Place[float64](k/2, nx), golden.Place[float64](k, ny)
				golden.FillF64(rng, x, k&3 == 3)
				golden.FillF64(rng, y, k&3 == 3)
				a := []float64{0}
				golden.FillF64(rng, a, false)
				if k == 3 {
					a[0] = special[n%len(special)]
				}
				if k == 0 { // y nearly cancels the product: any fused operation shows
					for i := range y {
						y[i] = -float64(a[0] * x[i])
					}
				}
				check(fmt.Sprint("n", n), a[0], x, y)
			}
		}
		// Every distance to a 16-byte boundary, which the original treats separately.
		for off := 0; off < 8; off++ {
			for _, n := range []int{1, 2, 3, 4, 5, 19, 20, 50} {
				x, y := golden.Off[float64](off/2*8, n), golden.Off[float64](off*8, n)
				golden.FillF64(rng, x, false)
				golden.FillF64(rng, y, false)
				check(fmt.Sprint("off", off), 1.1, x, y)
			}
		}
		// x and y may be the same slice.
		for _, n := range []int{1, 7, 8, 40, 77} {
			y := golden.Place[float64](n, n)
			golden.FillF64(rng, y, false)
			want := append([]float64(nil), y...)
			refAxpy(-0.3, want, want)
			c := rec.Case(im.Name, "alias", y)
			im.Fn(-0.3, y, y)
			if d := golden.Diff(y, want); d != "" {
				t.Fatalf("%s alias n=%d: %s", im.Name, n, d)
			}
			c.Out(y)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{3, 16, 100, 1024, 65536} {
		x, y := make([]float64, n), make([]float64, n)
		golden.FillF64(golden.NewRand(1), x, false)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, 8*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(1e-9, x, y)
			}
		})
		golden.Ref(b, "go", label, 8*n, func(N int) {
			for i := 0; i < N; i++ {
				refAxpy(1e-9, x, y)
			}
		})
	}
}
