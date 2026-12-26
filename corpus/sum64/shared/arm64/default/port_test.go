//go:build arm64 || plan9_record

package matfuncs

import (
	"fmt"
	"math"
	"math/big"
	"math/rand/v2"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(x []float64) float64

// refSum returns the correctly rounded sum of the terms and the sum of their magnitudes.
func refSum(x []float64) (sum, abs float64) {
	s, a := new(big.Float).SetPrec(300), new(big.Float).SetPrec(100)
	for i := range x {
		v := float64(x[i])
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
				x := portPlace(k, n)
				portFill(rng, x)
				want, abs := refSum(x)
				c := rec.Case(im.Name, fmt.Sprint("n", n), x)
				c.Near(float64(im.Fn(x)), want, 2*float64(n+2)*0x1p-53*abs)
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
			for k := 0; k < 6; k++ {
				x := portPlace(k, n)
				portFill(rng, x)
				want := float64(0)
				if n > 0 {
					i, j := rng.IntN(n), rng.IntN(n)
					switch k {
					case 0: // all -0: the sum starts at +0
						for i := range x {
							x[i] = zero
						}
					case 1:
						x[i], want = inf, inf
					case 2:
						x[i], want = -inf, -inf
					case 3:
						x[i], want = nan, nan
					case 4: // infinities of both signs
						x[i], want = inf, inf
						if i != j {
							x[j], want = -inf, nan
						}
					case 5: // subnormal numbers are not flushed
						for i := range x {
							x[i] = 3 * math.SmallestNonzeroFloat64
							want += 3 * math.SmallestNonzeroFloat64
						}
					}
				}
				c := rec.Case(im.Name, fmt.Sprint("n", n), x)
				got := im.Fn(x)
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
			x := golden.Buf[float64](n)
			for i := range x {
				x[i] = float64(i%7 - 3)
			}
			sum, _ := refSum(x)
			for i := range x {
				old := x[i]
				before, _ := refSum(x[i : i+1])
				x[i] = 1 << 15
				after, _ := refSum(x[i : i+1])
				if got, want := im.Fn(x), float64(sum+after-before); got != want {
					t.Fatalf("%s n=%d: element %d: got %v want %v", im.Name, n, i, got, want)
				}
				x[i] = old
			}
		}
	})
}

var portSink float64

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{3, 8, 31, 128, 2048, 65536} {
		x := make([]float64, n)
		portFill(golden.NewRand(1), x)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, 8*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				portSink += fn(x)
			}
		})
		golden.Ref(b, "go", label, 8*n, func(N int) {
			for i := 0; i < N; i++ {
				portSink += portGo(x)
			}
		})
	}
}

func portGo(x []float64) (sum float64) {
	for _, v := range x {
		sum += v
	}
	return sum
}
