//go:build arm64 || plan9_record

package f64

import (
	"fmt"
	"math"
	"math/big"
	"math/rand/v2"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(x, y []float64) float64

// refDot returns the correctly rounded sum of products and the sum of their magnitudes.
func refDot(x, y []float64) (sum, abs float64) {
	s, p, a := new(big.Float).SetPrec(2200), new(big.Float).SetPrec(200), new(big.Float).SetPrec(200)
	for i, v := range x {
		p.Mul(a.SetFloat64(v), new(big.Float).SetFloat64(y[i]))
		s.Add(s, p)
		m, _ := p.Float64()
		abs += math.Abs(m)
	}
	sum, _ = s.Float64()
	return sum, abs
}

// portFill writes values with exponents from -20 to 20 and random signs.
func portFill(r *rand.Rand, d []float64) {
	for i := range d {
		d[i] = math.Float64frombits(r.Uint64()&^(0x7ff<<52) | uint64(1003+r.IntN(41))<<52)
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(9)
		for _, n := range golden.Lens(70, 127, 128, 129, 300) {
			for k := 0; k < 4; k++ {
				x, y := golden.Place[float64](k, n), golden.Place[float64](k+1, n)
				portFill(rng, x)
				portFill(rng, y)
				want, abs := refDot(x, y)
				c := rec.Case(im.Name, fmt.Sprint("n", n), x, y)
				c.Near(im.Fn(x, y), want, 2*float64(n+2)*0x1p-53*abs)
			}
		}
	})
}

// TestPortPosition uses small integers, whose sums are exact, to show that
// every element is used exactly once and that nothing past len(x) is read.
func TestPortPosition(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for _, n := range golden.Lens(70, 128, 200) {
			x, y := golden.Buf[float64](n), golden.Buf[float64](n)
			for i := range x {
				x[i], y[i] = float64(i%7+1), float64(i%5-2)
			}
			sum := 0.0
			for i := range x {
				sum += float64(x[i] * y[i])
			}
			for i := range x {
				old := x[i]
				x[i] += 1 << 20
				if got, want := im.Fn(x, y), sum+float64(1<<20*y[i]); got != want {
					t.Fatalf("%s n=%d: element %d: got %v want %v", im.Name, n, i, got, want)
				}
				x[i] = old
			}
			if n > 0 {
				x[n/2], y[n/2] = math.Inf(1), 1
				if got := im.Fn(x, y); !math.IsInf(got, 1) {
					t.Fatalf("%s n=%d: infinity is lost: %v", im.Name, n, got)
				}
			}
		}
	})
}

// TestPortLimits has NaN and infinities in either operand, and products that are
// subnormal and must not be flushed to zero.
func TestPortLimits(t *testing.T) {
	inf, nan := float64(math.Inf(1)), float64(math.NaN())
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for _, n := range golden.Lens(70, 128)[1:] {
			a, b := golden.Buf[float64](n), golden.Buf[float64](n)
			for i := range a {
				a[i], b[i] = 0x1p-600, 0x1p-474
			}
			if got, want := im.Fn(a, b), float64(n)*0x1p-1074; got != want {
				t.Fatalf("%s n=%d: subnormal sum: got %v want %v", im.Name, n, got, want)
			}
			for i := range a {
				for _, v := range [][3]float64{{inf, 1, inf}, {1, inf, inf}, {inf, 0, nan}, {nan, 1, nan}, {1, nan, nan}} {
					x, y := a[i], b[i]
					a[i], b[i] = v[0], v[1]
					if got := im.Fn(a, b); !golden.Same(got, v[2]) {
						t.Fatalf("%s n=%d: %v and %v at %d: got %v want %v", im.Name, n, v[0], v[1], i, got, v[2])
					}
					a[i], b[i] = x, y
				}
			}
		}
	})
}

var portSink float64

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{3, 8, 31, 128, 2048} {
		x, y := make([]float64, n), make([]float64, n)
		rng := golden.NewRand(1)
		portFill(rng, x)
		portFill(rng, y)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, 8*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				portSink += fn(x, y)
			}
		})
		golden.Ref(b, "go", label, 8*n, func(N int) {
			for i := 0; i < N; i++ {
				portSink += portDot(x, y)
			}
		})
	}
}

func portDot(x, y []float64) (sum float64) {
	y = y[:len(x)]
	for i, v := range x {
		sum += y[i] * v
	}
	return sum
}
