//go:build arm64 || plan9_record

package f64

import (
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(alpha float64, x []float64, n, incX uintptr)

// refScalInc is the documented loop, starting at x[ix].
func refScalInc(alpha float64, x []float64, ix, n, incX int) {
	for ; n > 0; n-- {
		x[ix] *= alpha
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
				x := golden.Place[float64](k/2+k, nx)
				golden.FillF64(rng, x, k%4 == 3)
				golden.FillF64(rng, a, k == 3)
				want := append([]float64(nil), x...)
				refScalInc(a[0], want, ix, n, s[0])
				from := x[ix:]
				c := rec.Case(im.Name, fmt.Sprint("n", n), a, x)
				im.Fn(a[0], from, uintptr(n), uintptr(s[0]))
				if d := golden.Diff(x, want); d != "" {
					t.Fatalf("%s n=%d stride=%v: %s", im.Name, n, s[0], d)
				}
				c.Out(x)
			}
		}
		// With incX = 0 the original loads x once per group, unlike the documented loop.
		for n := 0; n < 12; n++ {
			for k := 0; k < 2; k++ {
				x := golden.Buf[float64](1)
				golden.FillF64(rng, x, false)
				c := rec.Case(im.Name, "zero", x)
				im.Fn(1.1, x, uintptr(n), 0)
				c.Out(x)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{3, 16, 100, 1024, 16384} {
		x := make([]float64, 2*n)
		golden.FillF64(golden.NewRand(1), x, false)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, 8*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(-1, x, uintptr(n), 2)
			}
		})
		golden.Ref(b, "go", label, 8*n, func(N int) {
			for i := 0; i < N; i++ {
				refScalInc(-1, x, 0, n, 2)
			}
		})
	}
}
