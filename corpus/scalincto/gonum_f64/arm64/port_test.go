//go:build arm64 || plan9_record

package f64

import (
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(dst []float64, incDst uintptr, alpha float64, x []float64, n, incX uintptr)

// refScalIncTo is the documented loop, starting at dst[id] and x[ix].
func refScalIncTo(dst []float64, id, incDst int, alpha float64, x []float64, ix, n, incX int) {
	for ; n > 0; n-- {
		dst[id] = alpha * x[ix]
		id += incDst
		ix += incX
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
				id, nd := portStart(n, s[2], k%5)
				dst, x := golden.Place[float64](k+1, nd), golden.Place[float64](k/2+k, nx)
				golden.FillF64(rng, dst, false)
				golden.FillF64(rng, x, k%4 == 3)
				golden.FillF64(rng, a, k == 3)
				want := append([]float64(nil), dst...)
				refScalIncTo(want, id, s[2], a[0], x, ix, n, s[0])
				to, from := dst[id:], x[ix:]
				c := rec.Case(im.Name, fmt.Sprint("n", n), a, x)
				im.Fn(to, uintptr(s[2]), a[0], from, uintptr(n), uintptr(s[0]))
				if d := golden.Diff(dst, want); d != "" {
					t.Fatalf("%s n=%d strides=%v: %s", im.Name, n, s, d)
				}
				c.Out(dst)
			}
		}
		// With zero strides and dst = x the original loads x once per group, unlike the documented loop.
		for n := 0; n < 12; n++ {
			for k := 0; k < 2; k++ {
				x := golden.Buf[float64](1)
				golden.FillF64(rng, x, false)
				c := rec.Case(im.Name, "zero", x)
				im.Fn(x, 0, 1.1, x, uintptr(n), 0)
				c.Out(x)
			}
		}
	})
}

// TestPortMatrix has dst and x in one matrix, as BLAS routines do: two columns, or the same one twice.
func TestPortMatrix(t *testing.T) {
	rec := golden.Open(t, "matrix")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(4)
		for i := range 160 {
			n, lda := 1+i%20, 2+i/2%4
			m := golden.Place[float64](i, n*lda)
			golden.FillF64(rng, m, false)
			id, ix, inc := rng.IntN(lda), rng.IntN(lda), lda
			if i%3 == 0 { // from the last row up
				id, ix, inc = id+(n-1)*lda, ix+(n-1)*lda, -lda
			}
			want := append([]float64(nil), m...)
			refScalIncTo(want, id, inc, 1.1, want, ix, n, inc)
			c := rec.Case(im.Name, "matrix", m, id, ix, inc)
			im.Fn(m[id:], uintptr(inc), 1.1, m[ix:], uintptr(n), uintptr(inc))
			if d := golden.Diff(m, want); d != "" {
				t.Fatalf("%s n=%d inc=%d id=%d ix=%d: %s", im.Name, n, inc, id, ix, d)
			}
			c.Out(m)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{3, 16, 100, 1024, 16384} {
		dst, x := make([]float64, 3*n), make([]float64, 2*n)
		golden.FillF64(golden.NewRand(1), x, false)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, 8*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(dst, 3, 1.1, x, uintptr(n), 2)
			}
		})
		golden.Ref(b, "go", label, 8*n, func(N int) {
			for i := 0; i < N; i++ {
				refScalIncTo(dst, 0, 3, 1.1, x, 0, n, 2)
			}
		})
	}
}
