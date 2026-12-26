//go:build arm64 || plan9_record

// Origin: portGo from gonum/gonum, internal/asm/f64/stubs_noasm.go (BSD-3-Clause).

package f64

import (
	"fmt"
	"math"
	"math/big"
	"math/rand/v2"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(x []float64, n, incX int) (sum float64)

// refL1 adds magnitudes in eight groups by i%8, then the groups, then the last
// n%8 elements one by one. This fixes the rounding.
func refL1(d []float64) float64 {
	var s [8]float64
	m := len(d) / 8 * 8
	for i, v := range d[:m] {
		s[i%8] += math.Abs(v)
	}
	sum := ((s[0] + s[1]) + (s[2] + s[3])) + ((s[4] + s[5]) + (s[6] + s[7]))
	for _, v := range d[m:] {
		sum += math.Abs(v)
	}
	return sum
}

// refExact returns the correctly rounded sum of magnitudes.
func refExact(d []float64) float64 {
	s, a := new(big.Float).SetPrec(200), new(big.Float)
	for _, v := range d {
		s.Add(s, a.SetFloat64(math.Abs(v)))
	}
	sum, _ := s.Float64()
	return sum
}

func portFill(r *rand.Rand, d []float64) {
	for i := range d {
		d[i] = math.Ldexp(1+r.Float64(), r.IntN(41)-20)
		if r.IntN(2) == 0 {
			d[i] = -d[i]
		}
	}
}

type portInput struct {
	d, buf, x []float64
	n, inc    int
}

var portInc = []int{1, 2, 3, -1, -2, 7, -5}

// portArgs spreads d over a buffer with some stride; the gaps are NaN. With a
// negative stride x begins at the last element of the buffer.
func portArgs(_ *rand.Rand, d []float64, k int) portInput {
	n := len(d)
	inc := portInc[max(0, k+k/7+n)%len(portInc)]
	if k < 0 { // benchmark
		k, inc = 0, 2
	}
	step := max(inc, -inc)
	buf := golden.Place[float64](k, max(0, (n-1)*step+1))
	if n == 0 {
		return portInput{d, buf, buf, 0, int(inc)}
	}
	for i := range buf {
		buf[i] = math.NaN()
	}
	x := buf
	if inc < 0 {
		x = buf[len(buf)-1:]
	}
	for i, v := range d {
		if inc < 0 {
			buf[len(buf)-1-i*step] = v
		} else {
			buf[i*step] = v
		}
	}
	return portInput{d, buf, x, int(n), int(inc)}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(9)
		for _, n := range golden.Lens(70, 128, 300) {
			for k := 0; k < 14; k++ {
				d := make([]float64, n)
				portFill(rng, d)
				special := true
				switch {
				case n > 0 && k == 9: // subnormal
					for i := range d {
						d[i] = float64(i%3-1) * math.SmallestNonzeroFloat64
					}
				case n > 0 && k == 10:
					d[rng.IntN(n)] = math.NaN()
				case n > 0 && k == 11:
					d[rng.IntN(n)] = math.Inf(1)
				case n > 0 && k == 12: // -Inf also works on amd64 when repeated
					d[rng.IntN(n)], d[rng.IntN(n)] = math.Inf(-1), math.Inf(-1)
				case k == 13:
					for i := range d {
						d[i] = math.Copysign(0, -1)
					}
				default:
					special = false
				}
				want := refL1(d)
				if e := refExactOr(d, want, special); math.Abs(want-e) > float64(n)*0x1p-53*e {
					t.Fatalf("the reference is wrong: %v, exact sum %v", want, e)
				}
				a := portArgs(rng, d, k)
				c := rec.Case(im.Name, fmt.Sprint("n", n), a.buf, a.n, a.inc)
				got := im.Fn(a.x, a.n, a.inc)
				if !golden.Same(got, want) {
					t.Fatalf("%s n=%d inc=%d k=%d: got %v want %v", im.Name, n, a.inc, k, got, want)
				}
				c.Out(got)
			}
		}
	})
}

// TestPortZeroStride reads the same element n times.
func TestPortZeroStride(t *testing.T) {
	rec := golden.Open(t, "zero")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(10)
		for _, n := range golden.Lens(34, 100) {
			for k := 0; k < 2; k++ {
				x, d := golden.Place[float64](k, 1), make([]float64, n)
				portFill(rng, x)
				for i := range d {
					d[i] = x[0]
				}
				want := refL1(d)
				c := rec.Case(im.Name, fmt.Sprint("n", n), x, n)
				got := im.Fn(x, n, 0)
				if !golden.Same(got, want) {
					t.Fatalf("%s n=%d: got %v want %v", im.Name, n, got, want)
				}
				c.Out(got)
			}
		}
	})
}

func refExactOr(d []float64, want float64, special bool) float64 {
	if special {
		return want // the exact sum does not support NaN and infinities
	}
	return refExact(d)
}

var portSink float64

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{3, 8, 31, 128, 2048} {
		d := make([]float64, n)
		rng := golden.NewRand(1)
		portFill(rng, d)
		a := portArgs(rng, d, -9)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, 8*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				portSink += fn(a.x, a.n, a.inc)
			}
		})
		golden.Ref(b, "go", label, 8*n, func(N int) {
			for i := 0; i < N; i++ {
				portSink += portGo(a.x, a.n, a.inc)
			}
		})
	}
}

func portGo(x []float64, n, incX int) (sum float64) {
	for i := 0; i < n*incX; i += incX {
		sum += math.Abs(x[i])
	}
	return sum
}
