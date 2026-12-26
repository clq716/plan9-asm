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

type portFn = func(x []float32) float32

// refSum returns the correctly rounded sum of the terms and the sum of their magnitudes.
func refSum(x []float32) (sum, abs float64) {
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
func portFill(r *rand.Rand, d []float32) {
	for i := range d {
		v := math.Ldexp(1+r.Float64(), r.IntN(41)-20)
		if r.IntN(2) == 0 {
			v = -v
		}
		d[i] = float32(v)
	}
}

// portPlace returns buffers next to an inaccessible page and, for k > 3, at
// every alignment inside 16 bytes.
func portPlace(k, n int) []float32 {
	if k < 4 {
		return golden.Place[float32](k, n)
	}
	return golden.Off[float32]((k-3)*4, n)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(9)
		for _, n := range golden.Lens(130, 255, 256, 257, 300) {
			for k := 0; k < 7; k++ {
				x := portPlace(k, n)
				portFill(rng, x)
				want, abs := refSum(x)
				c := rec.Case(im.Name, fmt.Sprint("n", n), x)
				c.Near(float64(im.Fn(x)), want, 2*float64(n+2)*0x1p-24*abs)
			}
		}
	})
}

// TestPortSpecial has results that do not depend on the grouping.
func TestPortSpecial(t *testing.T) {
	rec := golden.Open(t, "special")
	inf, nan, zero := float32(math.Inf(1)), float32(math.NaN()), float32(math.Copysign(0, -1))
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(10)
		for _, n := range golden.Lens(130, 128) {
			for k := 0; k < 6; k++ {
				x := portPlace(k, n)
				portFill(rng, x)
				want := float32(0)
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
							x[i] = 3 * math.SmallestNonzeroFloat32
							want += 3 * math.SmallestNonzeroFloat32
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
		for _, n := range golden.Lens(130, 128, 200) {
			x := golden.Buf[float32](n)
			for i := range x {
				x[i] = float32(i%7 - 3)
			}
			sum, _ := refSum(x)
			for i := range x {
				old := x[i]
				before, _ := refSum(x[i : i+1])
				x[i] = 1 << 15
				after, _ := refSum(x[i : i+1])
				if got, want := im.Fn(x), float32(sum+after-before); got != want {
					t.Fatalf("%s n=%d: element %d: got %v want %v", im.Name, n, i, got, want)
				}
				x[i] = old
			}
		}
	})
}

var portSink float32

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{3, 8, 31, 128, 2048, 65536} {
		x := make([]float32, n)
		portFill(golden.NewRand(1), x)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, 4*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				portSink += fn(x)
			}
		})
		golden.Ref(b, "go", label, 4*n, func(N int) {
			for i := 0; i < N; i++ {
				portSink += portGo(x)
			}
		})
	}
}

func portGo(x []float32) (sum float32) {
	for _, v := range x {
		sum += v
	}
	return sum
}
