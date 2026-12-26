//go:build arm64 || plan9_record

package f64

import (
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(x, y []float64, n, incX, incY, ix, iy uintptr) (sum float64)

// refDotInc groups like the original: even and odd positions are summed
// separately, except that the last element of an odd count goes to the odd sum.
// The conversions keep the compiler from fusing.
func refDotInc(x, y []float64, n, incX, incY, ix, iy int) float64 {
	var even, odd float64
	for k := 0; k < n; k++ {
		p := float64(x[ix+k*incX] * y[iy+k*incY])
		if k%2 == 0 && k != n-1 {
			even += p
		} else {
			odd += p
		}
	}
	return even + odd
}

// portDot is the documented loop.
func portDot(x, y []float64, n, incX, incY, ix, iy int) (sum float64) {
	for ; n > 0; n-- {
		sum += x[ix] * y[iy]
		ix += incX
		iy += incY
	}
	return sum
}

// portDot2 is the same with two accumulators.
func portDot2(x, y []float64, n, incX, incY, ix, iy int) float64 {
	var a, b float64
	for ; n > 1; n -= 2 {
		a += x[ix] * y[iy]
		b += x[ix+incX] * y[iy+incY]
		ix += 2 * incX
		iy += 2 * incY
	}
	if n > 0 {
		a += x[ix] * y[iy]
	}
	return a + b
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

// portStrides holds strides, small and large, up and down.
var portStrides = [][3]int{{1, 1, 1}, {2, 3, 4}, {-1, 1, 2}, {1, -1, -1}, {-3, -2, 5}, {5, 1, -4}, {1, 17, 3}, {-40, 7, -33}}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range portLens {
			for k, s := range portStrides {
				ix, nx := portStart(n, s[0], k%3)
				iy, ny := portStart(n, s[1], k/2)
				x, y := golden.Place[float64](k, nx), golden.Place[float64](k/2, ny)
				golden.FillF64(rng, x, k == 3)
				golden.FillF64(rng, y, k == 3)
				want := refDotInc(x, y, n, s[0], s[1], ix, iy)
				c := rec.Case(im.Name, fmt.Sprint("n", n), x, y)
				got := im.Fn(x, y, uintptr(n), uintptr(s[0]), uintptr(s[1]), uintptr(ix), uintptr(iy))
				if !golden.Same(got, want) {
					t.Fatalf("%s n=%d strides=%v: got %v want %v", im.Name, n, s, got, want)
				}
				c.Out(got)
			}
		}
		// All products are -0: the sum is +0 because it starts at +0. Anything
		// left in an accumulator shows here.
		for n := 0; n < 12; n++ {
			x, y := golden.Buf[float64](n+1), golden.Buf[float64](n+1)
			golden.FillF64(rng, x, false)
			for i := range x {
				y[i] = 0
				x[i] = min(x[i], -x[i])
			}
			want := refDotInc(x, y, n, 1, 1, 1, 1)
			c := rec.Case(im.Name, "zero", x, y)
			got := im.Fn(x, y, uintptr(n), 1, 1, 1, 1)
			if !golden.Same(got, want) {
				t.Fatalf("%s zero n=%d: got %v want %v", im.Name, n, got, want)
			}
			c.Out(got)
		}
	})
}

var portSink float64

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{3, 16, 100, 1024, 16384} {
		x, y := make([]float64, 2*n), make([]float64, 3*n)
		golden.FillF64(golden.NewRand(1), x, false)
		golden.FillF64(golden.NewRand(2), y, false)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, 8*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				portSink += fn(x, y, uintptr(n), 2, 3, 0, 0)
			}
		})
		golden.Ref(b, "go", label, 8*n, func(N int) {
			for i := 0; i < N; i++ {
				portSink += portDot(x, y, n, 2, 3, 0, 0)
			}
		})
		golden.Ref(b, "go2acc", label, 8*n, func(N int) {
			for i := 0; i < N; i++ {
				portSink += portDot2(x, y, n, 2, 3, 0, 0)
			}
		})
	}
}
