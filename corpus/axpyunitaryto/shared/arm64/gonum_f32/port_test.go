//go:build arm64 || plan9_record

package f32

import (
	"fmt"
	"math"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func([]float32, float32, []float32, []float32)

// refAxpyTo is the documented loop. The conversion keeps the compiler from
// fusing the product and the sum on arm64.
func refAxpyTo(dst []float32, alpha float32, x, y []float32) {
	for i := range min(len(dst), len(x), len(y)) {
		dst[i] = float32(alpha*x[i]) + y[i]
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		special := []float32{0, float32(math.Copysign(0, -1)), 1, -1, float32(math.Inf(1)), float32(math.NaN()), math.MaxFloat32, math.SmallestNonzeroFloat32}
		check := func(group string, dst []float32, alpha float32, x, y []float32) {
			t.Helper()
			want := append([]float32(nil), dst...)
			refAxpyTo(want, alpha, x, y)
			c := rec.Case(im.Name, group, alpha, x, y)
			im.Fn(dst, alpha, x, y)
			if d := golden.Diff(dst, want); d != "" {
				t.Fatalf("%s %s alpha=%v len(x)=%d: %s", im.Name, group, alpha, len(x), d)
			}
			c.Out(dst)
		}
		for _, n := range golden.Lens(100, 255, 256, 257, 1000, 4096) {
			for k := 0; k < 8; k++ {
				// The slices that are longer than n must be ignored beyond n;
				// each of the three is the shortest one in some case.
				nd, nx, ny, more := n, n, n, 1+n%37
				switch k {
				case 4:
					nd, nx = nd+more, nx+more
				case 5:
					nd, ny = nd+more, ny+2*more
				case 6:
					nx, ny = nx+more, ny+2*more
				case 7:
					nd += more
				}
				dst, x, y := golden.Place[float32](k, nd), golden.Place[float32](k/2, nx), golden.Place[float32](k/4+k, ny)
				golden.FillF32(rng, dst, false)
				golden.FillF32(rng, x, k&3 == 3)
				golden.FillF32(rng, y, k&3 == 3)
				a := []float32{0}
				golden.FillF32(rng, a, false)
				if k == 3 {
					a[0] = special[n%len(special)]
				}
				if k == 0 { // y nearly cancels the product: any fused operation shows
					for i := range y {
						y[i] = -float32(a[0] * x[i])
					}
				}
				check(fmt.Sprint("n", n), dst, a[0], x, y)
			}
		}
		// Every distance to a 16-byte boundary, which the original treats separately.
		for off := 0; off < 8; off++ {
			for _, n := range []int{1, 2, 3, 4, 5, 19, 20, 50} {
				dst, x, y := golden.Off[float32]((off+3)%8*4, n), golden.Off[float32](off/2*4, n), golden.Off[float32](off*4, n)
				golden.FillF32(rng, dst, false)
				golden.FillF32(rng, x, false)
				golden.FillF32(rng, y, false)
				check(fmt.Sprint("off", off), dst, 1.1, x, y)
			}
		}
		// dst may be the same slice as x, as y, or as both.
		for _, n := range []int{1, 7, 8, 40, 77} {
			for k := 0; k < 3; k++ {
				dst, z := golden.Place[float32](n, n), golden.Place[float32](n+1, n)
				golden.FillF32(rng, dst, false)
				golden.FillF32(rng, z, false)
				x, y := [][]float32{dst, z, dst}[k], [][]float32{z, dst, dst}[k]
				want := make([]float32, n)
				refAxpyTo(want, -0.3, x, y)
				c := rec.Case(im.Name, "alias", x, y)
				im.Fn(dst, -0.3, x, y)
				if d := golden.Diff(dst, want); d != "" {
					t.Fatalf("%s alias n=%d k=%d: %s", im.Name, n, k, d)
				}
				c.Out(dst)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{3, 16, 100, 1024, 65536} {
		dst, x, y := make([]float32, n), make([]float32, n), make([]float32, n)
		golden.FillF32(golden.NewRand(1), x, false)
		golden.FillF32(golden.NewRand(2), y, false)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, 4*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(dst, 1.1, x, y)
			}
		})
		golden.Ref(b, "go", label, 4*n, func(N int) {
			for i := 0; i < N; i++ {
				refAxpyTo(dst, 1.1, x, y)
			}
		})
	}
}
