//go:build arm64 || plan9_record

// Origin: portGo from gonum/gonum, internal/asm/f64/l2norm_noasm.go (BSD-3-Clause).

package f64

import (
	"fmt"
	"math"
	"math/big"
	"math/rand/v2"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(x, y []float64) (norm float64)

// refNorm returns the square root of the sum of squares with one rounding at the end.
func refNorm(d []float64) float64 {
	s, a := new(big.Float).SetPrec(200), new(big.Float).SetPrec(110)
	for _, v := range d {
		switch {
		case math.IsNaN(v):
			return math.NaN()
		case math.IsInf(v, 0):
			for _, w := range d {
				if math.IsNaN(w) {
					return w
				}
			}
			return math.Inf(1)
		}
		a.SetFloat64(v)
		s.Add(s, a.Mul(a, a))
	}
	r, _ := s.Sqrt(s).Float64()
	return r
}

// portKinds are ranges of exponents: ordinary, squares overflow, squares
// underflow, subnormal, around both thresholds of the fast path, everything,
// squares subnormal, squares just normal (a wrong threshold accepts them).
var portKinds = [][2]int{{-20, 20}, {990, 1018}, {-1022, -960}, {-1074, -1060}, {-465, -435}, {500, 516}, {-1074, 1018}, {-560, -520}, {-519, -508}}

// portFill also puts zeros at the start and in between.
func portFill(r *rand.Rand, d []float64, kind int) {
	lo, hi := portKinds[kind][0], portKinds[kind][1]
	zeros := r.IntN(4)
	for i := range d {
		d[i] = math.Ldexp(1+r.Float64(), lo+r.IntN(hi-lo+1))
		if r.IntN(2) == 0 {
			d[i] = -d[i]
		}
		if zeros == 0 && (i < 3 || r.IntN(4) == 0) {
			d[i] = 0
		}
	}
}

type portInput struct{ d, x, y []float64 }

// portArgs builds x and y whose rounded differences are about d. The field d of
// the result has the differences themselves.
func portArgs(r *rand.Rand, d []float64, k int) portInput {
	place := func(k int) []float64 {
		if k < 0 { // benchmark: ordinary slices
			return make([]float64, len(d))
		}
		if k%3 == 2 {
			return golden.Off[float64](8*(1+k%2), len(d))
		}
		return golden.Place[float64](k%3, len(d))
	}
	x, y := place(k), place(k+1)
	e := make([]float64, len(d))
	for i, v := range d {
		x[i], y[i] = v, 0
		switch r.IntN(4) {
		case 0:
			x[i], y[i] = 0, -v
		case 1:
			if math.Abs(v) < 0x1p1000 {
				x[i], y[i] = -v, -2*v
			} else if v != v || math.IsInf(v, 0) {
				x[i], y[i] = v, 5 // also Inf - finite
			}
		case 2:
			if v != v {
				x[i], y[i] = math.Inf(1), math.Inf(1)
			}
		case 3:
			if k >= 8 && math.Abs(v) < 1 && math.Abs(v) > 0x1p-1000 {
				x[i], y[i] = v, v*0.3 // the subtraction rounds
			}
		}
		e[i] = x[i] - y[i]
	}
	return portInput{e, x, y}
}

func (a portInput) call(fn portFn) float64 { return fn(a.x, a.y) }

func portNear(c *golden.Case, got, want float64, n int) {
	c.Near(got, want, 4*float64(n+4)*0x1p-53*want+4*math.SmallestNonzeroFloat64)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(9)
		for _, n := range golden.Lens(36, 128, 300) {
			for k := range 2 * len(portKinds) {
				d := make([]float64, n)
				portFill(rng, d, k/2)
				a := portArgs(rng, d, k)
				want := refNorm(a.d)
				c := rec.Case(im.Name, fmt.Sprint("n", n), a.x, a.y)
				portNear(c, a.call(im.Fn), want, n)
			}
		}
	})
}

// TestPortSpecial has results that do not depend on rounding.
func TestPortSpecial(t *testing.T) {
	rec := golden.Open(t, "special")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(10)
		for _, n := range golden.Lens(40, 100) {
			for k := 0; k < 8; k++ {
				d := make([]float64, n)
				if k < 5 {
					portFill(rng, d, rng.IntN(len(portKinds)))
				}
				want := 0.0
				if n > 0 {
					i, j := rng.IntN(n), rng.IntN(n)
					switch k {
					case 0:
						d[0], want = math.NaN(), math.NaN()
					case 1:
						d[i], want = math.NaN(), math.NaN()
					case 2:
						d[i], want = math.Inf(1-2*(j&1)), math.Inf(1)
					case 3: // NaN wins, wherever it is
						d[i], d[j], want = math.Inf(1), math.NaN(), math.NaN()
					case 4: // the result itself overflows
						for i := range d {
							d[i] = math.MaxFloat64
						}
						want = math.Inf(1)
						if n == 1 {
							want = math.MaxFloat64
						}
					case 5: // one element: the norm is exact
						e := -1074 + rng.IntN(2098)
						if n%2 == 0 { // the square has few bits left
							e = -530 + rng.IntN(25)
						}
						want = math.Ldexp(1+rng.Float64(), e)
						d[i] = -want
					case 6:
						for i := range d {
							d[i] = math.Copysign(0, -1)
						}
					}
				}
				a := portArgs(rng, d, k)
				c := rec.Case(im.Name, fmt.Sprint("n", n), a.x, a.y)
				got := a.call(im.Fn)
				if !golden.Same(got, want) {
					t.Fatalf("%s n=%d k=%d: got %v want %v", im.Name, n, k, got, want)
				}
				c.Out(got)
			}
		}
	})
}

// TestPortPosition recovers the integer sum of squares from the result, to
// show that every element is used exactly once, in both passes.
func TestPortPosition(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(11)
		for _, n := range golden.Lens(50, 100) {
			for i := range n {
				for _, scale := range []float64{1, 0x1p600, 0x1p-600} {
					d := make([]float64, n)
					sum := 0.0
					for j := range d {
						v := float64(j%7 + 1)
						if j == i {
							v = 1000
						}
						sum += float64(v * v)
						d[j] = v * scale
					}
					got := portArgs(rng, d, i%8).call(im.Fn) / scale
					if math.Round(got*got) != sum {
						t.Fatalf("%s n=%d: element %d: got %v want %v", im.Name, n, i, got*got, sum)
					}
				}
			}
		}
	})
}

// TestPortDifference has finite inputs whose difference overflows, and large
// equal ones.
func TestPortDifference(t *testing.T) {
	rec := golden.Open(t, "difference")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for _, n := range golden.Lens(40) {
			for k := 0; k <= min(n, 3); k++ {
				x, y := golden.Place[float64](k, n), golden.Place[float64](k+1, n)
				for i := range x {
					x[i], y[i] = math.MaxFloat64, math.MaxFloat64
				}
				want := 0.0
				if k > 0 {
					i := (k - 1) * (n - 1) / 2
					y[i], want = -y[i], math.Inf(1)
				}
				c := rec.Case(im.Name, fmt.Sprint("n", n), x, y)
				got := im.Fn(x, y)
				if got != want {
					t.Fatalf("%s n=%d k=%d: got %v want %v", im.Name, n, k, got, want)
				}
				c.Out(got)
			}
		}
	})
}

// TestPortUnequal uses slices of different lengths: the shorter one counts.
func TestPortUnequal(t *testing.T) {
	rec := golden.Open(t, "unequal")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for _, n := range golden.Lens(20, 40) {
			for _, extra := range []int{1, 2, 17, 40} {
				for k := 0; k < 4; k++ {
					x, y := golden.Place[float64](k/2, n+extra*(k&1)), golden.Place[float64](k/2, n+extra*(1-k&1))
					for i := range x {
						x[i] = 1000
					}
					for i := range y {
						y[i] = 1000
					}
					want := 0.0
					if n > 0 {
						x[n-1], want = 1003, 3
					}
					for i := n; i < len(x); i++ {
						x[i] = 2000
					}
					for i := n; i < len(y); i++ {
						y[i] = 2000
					}
					c := rec.Case(im.Name, fmt.Sprint("n", n), x, y)
					got := im.Fn(x, y)
					if got != want {
						t.Fatalf("%s len %d %d: got %v want %v", im.Name, len(x), len(y), got, want)
					}
					c.Out(got)
				}
			}
		}
	})
}

var portSink float64

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{3, 8, 31, 128, 2048, -128} {
		label, kind := fmt.Sprint("n=", n), 0
		if n < 0 { // squares overflow, second pass
			n, kind = -n, 1
			label = fmt.Sprint("huge n=", n)
		}
		rng := golden.NewRand(1)
		d := make([]float64, n)
		portFill(rng, d, kind)
		a := portArgs(rng, d, -9)
		x, y := a.x, a.y
		golden.Bench(b, impls, label, 8*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				portSink += fn(x, y)
			}
		})
		golden.Ref(b, "go", label, 8*n, func(N int) {
			for i := 0; i < N; i++ {
				portSink += portFast(x, y)
			}
		})
		golden.Ref(b, "go-scaled", label, 8*n, func(N int) {
			for i := 0; i < N; i++ {
				portSink += portGo(x, y)
			}
		})
	}
}

// portFast is the best plain Go version: plain squares, and the scaled loop only
// if their sum overflowed or is tiny, like the port.
func portFast(x, y []float64) float64 {
	s := 0.0
	y = y[:len(x)]
	for i, v := range x {
		v -= y[i]
		s += v * v
	}
	if s >= 0x1p-900 && s <= math.MaxFloat64 {
		return math.Sqrt(s)
	}
	return portGo(x, y)
}

// portGo is the plain Go version of gonum.
func portGo(x, y []float64) float64 {
	var scale float64
	sumSquares := 1.0
	y = y[:len(x)]
	for i, v := range x {
		v -= y[i]
		if v == 0 {
			continue
		}
		absxi := math.Abs(v)
		if math.IsNaN(absxi) {
			return math.NaN()
		}
		if scale < absxi {
			s := scale / absxi
			sumSquares = 1 + sumSquares*s*s
			scale = absxi
		} else {
			s := absxi / scale
			sumSquares += s * s
		}
	}
	if math.IsInf(scale, 1) {
		return math.Inf(1)
	}
	return scale * math.Sqrt(sumSquares)
}
