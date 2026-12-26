//go:build arm64 || plan9_record

package asm

import (
	"fmt"
	"math"
	"math/big"
	"math/rand/v2"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(x []float32, y []float32) float32

// refSum returns the correctly rounded sum of squared differences and its float64
// magnitude for the error bound.
func refSum(a, b []float32) (sum, abs float64) {
	s, d, y := new(big.Float).SetPrec(2200), new(big.Float).SetPrec(200), new(big.Float).SetPrec(200)
	for i, v := range a {
		d.SetFloat64(float64(v))
		d.Sub(d, y.SetFloat64(float64(b[i])))
		s.Add(s, d.Mul(d, d))
	}
	sum, _ = s.Float64()
	return sum, sum
}

// portFill writes values with exponents from -10 to 10 and random signs.
func portFill(r *rand.Rand, d []float32) {
	for i := range d {
		d[i] = math.Float32frombits(r.Uint32()&^(0xff<<23) | uint32(117+r.IntN(21))<<23)
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(9)
		for _, n := range golden.Lens(100, 127, 128, 129, 300) {
			for k := 0; k < 4; k++ {
				a, b := golden.Place[float32](k, n), golden.Place[float32](k+k/2+1, n)
				portFill(rng, a)
				portFill(rng, b)
				want, abs := refSum(a, b)
				c := rec.Case(im.Name, fmt.Sprint("n", n), a, b)
				got := im.Fn(a, b)
				c.Near(float64(got), want, 2*float64(n+4)*0x1p-24*abs)
			}
		}
	})
}

// TestPortPosition uses small integers, whose sums are exact, to show that
// every element is used exactly once and that only len(x) elements are read.
func TestPortPosition(t *testing.T) {
	portPosition(t, golden.Lens(100, 128, 200))
}

func portPosition(t *testing.T, lens []int) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for _, n := range lens {
			a, b := golden.Buf[float32](n), golden.Buf[float32](n+n%3)
			for i := range a {
				a[i] = float32(i%7 + 1)
			}
			for i := range b {
				b[i] = float32(i%5 - 2)
			}
			sum := float32(0)
			sq := func(v float32) float32 { return float32(v * v) }
			for i := range a {
				sum += sq(a[i] - b[i])
			}
			for i := range a {
				old := a[i]
				a[i] += 1 << 10
				if got, want := im.Fn(a, b), sum-sq(old-b[i])+sq(a[i]-b[i]); got != want {
					t.Fatalf("%s n=%d: element %d: got %v want %v", im.Name, n, i, got, want)
				}
				a[i] = old
			}
			if got := im.Fn(a, b); got != sum {
				t.Fatalf("%s n=%d: got %v want %v", im.Name, n, got, sum)
			}
			if n > 0 {
				a[n/2] = float32(math.Inf(1))
				if got := im.Fn(a, b); !math.IsInf(float64(got), 1) {
					t.Fatalf("%s n=%d: infinity is lost: %v", im.Name, n, got)
				}
				a[n/2] = float32(math.NaN())
				if got := im.Fn(a, b); got == got {
					t.Fatalf("%s n=%d: NaN is lost: %v", im.Name, n, got)
				}
			}
		}
	})
}

// TestPortLimits has NaN and infinities in either operand, and squares that are
// subnormal and must not be flushed to zero.
func TestPortLimits(t *testing.T) {
	inf, nan := float32(math.Inf(1)), float32(math.NaN())
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for _, n := range golden.Lens(70, 128)[1:] {
			a, b := golden.Buf[float32](n), golden.Buf[float32](n)
			for i := range a {
				a[i], b[i] = 0x1p-70, 0
			}
			if got, want := im.Fn(a, b), float32(n)*0x1p-140; got != want {
				t.Fatalf("%s n=%d: subnormal sum: got %v want %v", im.Name, n, got, want)
			}
			for i := range a {
				for _, v := range [][3]float32{{inf, 1, inf}, {1, inf, inf}, {inf, inf, nan}, {nan, 1, nan}, {1, nan, nan}} {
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

var (
	portSink  float32
	portOther portFn // an existing arm64 version, for the benchmark only
)

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{3, 8, 16, 31, 128, 768, 4096} {
		x, y := make([]float32, n), make([]float32, n)
		rng := golden.NewRand(1)
		portFill(rng, x)
		portFill(rng, y)
		label := fmt.Sprint("n=", n)
		run := func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				portSink += fn(x, y)
			}
		}
		golden.Bench(b, impls, label, 4*n, run)
		if portOther != nil {
			golden.Ref(b, "asm:other", label, 4*n, func(N int) { run(portOther, N) })
		}
		golden.Ref(b, "go", label, 4*n, func(N int) {
			for i := 0; i < N; i++ {
				portSink += portPlain(x, y)
			}
		})
	}
}

func portPlain(a, b []float32) (sum float32) {
	b = b[:len(a)]
	for i := range a {
		d := a[i] - b[i]
		sum += d * d
	}
	return sum
}
