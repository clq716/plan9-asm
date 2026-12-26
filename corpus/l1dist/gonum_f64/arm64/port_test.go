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

type portFn = func(s, t []float64) (sum float64)

// refSum returns the correctly rounded sum of the terms and the sum of their magnitudes.
func refSum(x, y []float64) (sum, abs float64) {
	s, a := new(big.Float).SetPrec(300), new(big.Float).SetPrec(100)
	for i := range x[:min(len(x), len(y))] {
		v := math.Abs(float64(x[i] - y[i]))
		s.Add(s, a.SetFloat64(v))
		abs += math.Abs(v)
	}
	sum, _ = s.Float64()
	return sum, abs
}

// portFill writes values with exponents from -20 to 20 and random signs.
func portFill(r *rand.Rand, d []float64) {
	for i := range d {
		v := math.Ldexp(1+r.Float64(), r.IntN(41)-20)
		if r.IntN(2) == 0 {
			v = -v
		}
		d[i] = float64(v)
	}
}

// portPlace returns buffers next to an inaccessible page and, for k > 3, at
// every alignment inside 16 bytes.
func portPlace(k, n int) []float64 {
	if k < 4 {
		return golden.Place[float64](k, n)
	}
	return golden.Off[float64]((k-3)*8, n)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(9)
		for _, n := range golden.Lens(70, 255, 256, 257, 300) {
			for k := 0; k < 5; k++ {
				x, y := portPlace(k, n), portPlace(k+1, n)
				portFill(rng, x)
				portFill(rng, y)
				want, abs := refSum(x, y)
				c := rec.Case(im.Name, fmt.Sprint("n", n), x, y)
				c.Near(float64(im.Fn(x, y)), want, 2*float64(n+2)*0x1p-53*abs)
			}
		}
	})
}

// TestPortSpecial has results that do not depend on the grouping.
func TestPortSpecial(t *testing.T) {
	rec := golden.Open(t, "special")
	inf, nan, zero := math.Inf(1), math.NaN(), math.Copysign(0, -1)
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(10)
		for _, n := range golden.Lens(66, 128) {
			for k := 0; k < 10; k++ {
				x, y := portPlace(k%6, n), portPlace(k%6+1, n)
				portFill(rng, x)
				portFill(rng, y)
				want := float64(0)
				if n > 0 {
					i, j := rng.IntN(n), rng.IntN(n)
					switch k {
					case 0: // all -0: the sum starts at +0
						for i := range x {
							x[i] = zero
							y[i] = 0
						}
					case 1:
						x[i], want = inf, inf
					case 2:
						x[i], want = -inf, inf
					case 3:
						x[i], want = nan, nan
					case 4: // infinities of both signs
						x[i], want = inf, inf
						if i != j {
							x[j], want = -inf, inf
						}
					case 5: // subnormal numbers are not flushed
						for i := range x {
							x[i] = 3 * math.SmallestNonzeroFloat64
							y[i] = 0
							want += 3 * math.SmallestNonzeroFloat64
						}
					case 6: // only in the second operand
						y[i], want = inf, inf
					case 7:
						y[i], want = nan, nan
					case 8: // Inf-Inf
						x[i], y[i], want = inf, inf, nan
					case 9: // finite values, but the difference overflows
						x[i], y[i], want = -math.MaxFloat64, math.MaxFloat64, inf
					}
				}
				c := rec.Case(im.Name, fmt.Sprint("n", n), x, y)
				got := im.Fn(x, y)
				if !golden.Same(got, want) {
					t.Fatalf("%s n=%d k=%d: got %v want %v", im.Name, n, k, got, want)
				}
				c.Out(got)
			}
		}
	})
}

// TestPortPosition uses small integers, whose sums are exact, to show that
// every element is used exactly once.
func TestPortPosition(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for _, n := range golden.Lens(66, 128, 200) {
			x, y := golden.Buf[float64](n), golden.Buf[float64](n)
			for i := range x {
				x[i], y[i] = float64(i%7-3), float64(i%5-2)
			}
			sum, _ := refSum(x, y)
			for i := range x {
				old := x[i]
				before, _ := refSum(x[i:i+1], y[i:i+1])
				x[i] = 1 << 15
				after, _ := refSum(x[i:i+1], y[i:i+1])
				if got, want := im.Fn(x, y), float64(sum+after-before); got != want {
					t.Fatalf("%s n=%d: element %d: got %v want %v", im.Name, n, i, got, want)
				}
				x[i] = old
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
						x[i] = float64(i + 100)
					}
					for i := range y {
						y[i] = float64(3 * i)
					}
					want, _ := refSum(x, y)
					c := rec.Case(im.Name, fmt.Sprint("n", n), x, y)
					got := im.Fn(x, y)
					if got != float64(want) {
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
	for _, n := range []int{3, 8, 31, 128, 2048, 65536} {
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
				portSink += portGo(x, y)
			}
		})
	}
}

func portGo(x, y []float64) (sum float64) {
	y = y[:len(x)]
	for i, v := range x {
		sum += math.Abs(y[i] - v)
	}
	return sum
}
