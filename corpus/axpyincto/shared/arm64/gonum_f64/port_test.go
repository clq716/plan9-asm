//go:build arm64 || plan9_record

package f64

import (
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(dst []float64, incDst, idst uintptr, alpha float64, x, y []float64, n, incX, incY, ix, iy uintptr)

// refAxpyIncTo is the documented loop; the conversion prevents fusing.
func refAxpyIncTo(dst []float64, incDst, idst int, alpha float64, x, y []float64, n, incX, incY, ix, iy int) {
	for ; n > 0; n-- {
		dst[idst] = float64(alpha*x[ix]) + y[iy]
		ix += incX
		iy += incY
		idst += incDst
	}
}

// portStart returns the first index of a walk over n elements with step inc and
// the length of the slice it needs, with extra unused elements before it.
func portStart(n, inc, extra int) (first, size int) {
	if n == 0 {
		return extra, extra + 1
	}
	if inc < 0 {
		return extra - (n-1)*inc, extra - (n-1)*inc + 1
	}
	return extra, extra + (n-1)*inc + 1
}

var portLens = golden.Lens(24, 63, 100, 101, 102, 103)

// portStrides holds pairs or triples of strides, small and large, up and down.
var portStrides = [][3]int{{1, 1, 1}, {2, 3, 4}, {-1, 1, 2}, {1, -1, -1}, {-3, -2, 5}, {5, 1, -4}, {1, 17, 3}, {-40, 7, -33}}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		a := make([]float64, 1)
		for _, n := range portLens {
			for k, s := range portStrides {
				ix, nx := portStart(n, s[0], k%3)
				iy, ny := portStart(n, s[1], k/2)
				id, nd := portStart(n, s[2], k%5)
				dst, x, y := golden.Place[float64](k+1, nd), golden.Place[float64](k, nx), golden.Place[float64](k/2, ny)
				golden.FillF64(rng, dst, false)
				golden.FillF64(rng, x, k%4 == 3)
				golden.FillF64(rng, y, k%4 == 3)
				golden.FillF64(rng, a, k == 3)
				want := append([]float64(nil), dst...)
				refAxpyIncTo(want, s[2], id, a[0], x, y, n, s[0], s[1], ix, iy)
				c := rec.Case(im.Name, fmt.Sprint("n", n), a, x, y)
				im.Fn(dst, uintptr(s[2]), uintptr(id), a[0], x, y, uintptr(n), uintptr(s[0]), uintptr(s[1]), uintptr(ix), uintptr(iy))
				if d := golden.Diff(dst, want); d != "" {
					t.Fatalf("%s n=%d strides=%v: %s", im.Name, n, s, d)
				}
				c.Out(dst)
			}
		}
		// With zero strides and dst = y the original loads y once per group, unlike the documented loop.
		for n := 0; n < 12; n++ {
			for k := 0; k < 2; k++ {
				x, y := golden.Buf[float64](3*n+1), golden.Buf[float64](n+1)
				golden.FillF64(rng, x, false)
				golden.FillF64(rng, y, false)
				c := rec.Case(im.Name, "zero", x, y)
				im.Fn(y, 0, 0, 1.1, x, y, uintptr(n), 3, 0, 1, 0)
				c.Out(y)
			}
		}
	})
}

// TestPortMatrix has dst, x and y in one matrix, as BLAS routines do: some of the columns are the same.
func TestPortMatrix(t *testing.T) {
	rec := golden.Open(t, "matrix")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(4)
		for i := range 160 {
			n, lda := 1+i%20, 2+i/2%4
			m := golden.Place[float64](i, n*lda)
			golden.FillF64(rng, m, false)
			id, ix, iy, inc := rng.IntN(lda), rng.IntN(lda), rng.IntN(lda), lda
			if i%3 == 0 { // from the last row up
				up := (n - 1) * lda
				id, ix, iy, inc = id+up, ix+up, iy+up, -lda
			}
			want := append([]float64(nil), m...)
			refAxpyIncTo(want, inc, id, 1.1, want, want, n, inc, inc, ix, iy)
			c := rec.Case(im.Name, "matrix", m, id, ix, iy, inc)
			im.Fn(m, uintptr(inc), uintptr(id), 1.1, m, m, uintptr(n), uintptr(inc), uintptr(inc), uintptr(ix), uintptr(iy))
			if d := golden.Diff(m, want); d != "" {
				t.Fatalf("%s n=%d inc=%d id=%d ix=%d iy=%d: %s", im.Name, n, inc, id, ix, iy, d)
			}
			c.Out(m)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{3, 16, 100, 1024, 16384} {
		dst, x, y := make([]float64, 8*n), make([]float64, 2*n), make([]float64, 3*n)
		golden.FillF64(golden.NewRand(1), x, false)
		golden.FillF64(golden.NewRand(2), y, false)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, 8*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(dst, 4, 0, 1.1, x, y, uintptr(n), 2, 3, 0, 0)
			}
		})
		golden.Ref(b, "go", label, 8*n, func(N int) {
			for i := 0; i < N; i++ {
				refAxpyIncTo(dst, 4, 0, 1.1, x, y, n, 2, 3, 0, 0)
			}
		})
	}
}
