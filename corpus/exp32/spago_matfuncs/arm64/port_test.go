//go:build arm64 || plan9_record

// Origin: the polynomial from nlpodyssey/spago, mat/internal/matfuncs/exp_amd64.s (BSD-2-Clause).

package matfuncs

import (
	"fmt"
	"math"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(x, y []float32)

// refExp is the single precision exp of the Cephes library for one value, with
// the limits of the original. Each product is converted, so that no compiler
// fuses it with a sum.
func refExp(x float32) float32 {
	const limit = 88.3762626647949
	if !(x < limit) { // also NaN
		x = limit
	}
	if x < -limit {
		x = -limit
	}
	n := float32(math.Floor(float64(float32(x*1.44269504088896341) + 0.5)))
	x += float32(n * -0.693359375)
	x += float32(n * 2.12194440e-4)
	p := float32(1.9875691500e-4)
	for _, c := range [5]float32{1.3981999507e-3, 8.3334519073e-3, 4.1665795894e-2, 1.6666665459e-1, 5.0000001201e-1} {
		p = float32(p*x) + c
	}
	x = x + float32(p*float32(x*x)) + 1
	return float32(x * math.Float32frombits(uint32(int32(n)+127)<<23))
}

func portCheck(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, k int, in *[8]float32) {
	t.Helper()
	x, y := golden.Place[float32](k, 8), golden.Place[float32](k/2, 8)
	copy(x, in[:])
	if k&4 != 0 {
		y = x // in place
	}
	var want [8]float32
	for i, v := range in {
		want[i] = refExp(v)
	}
	c := rec.Case(im.Name, group, x)
	im.Fn(x, y)
	for i, v := range in {
		if !golden.Same(y[i], want[i]) {
			t.Fatalf("%s: exp(%v = %#08x) = %v want %v", im.Name, v, math.Float32bits(v), y[i], want[i])
		}
	}
	c.Out(y)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		var x [8]float32
		for i := 0; i < 800; i++ {
			switch i % 4 {
			case 0:
				golden.FillF32(rng, x[:], true)
			case 1: // signalling and quiet NaNs, infinities and everything else
				for j := range x {
					x[j] = math.Float32frombits(rng.Uint32() | rng.Uint32()&0x7f800000)
				}
			default:
				lim := []float64{1, 100}[i%4-2]
				for j := range x {
					x[j] = float32(golden.Between(rng, -lim, lim))
				}
			}
			portCheck(t, rec, im, fmt.Sprint("random", i/40), i/4, &x)
		}
		// around the limits, zero, and the places where the exponent changes
		for i, v := range []float32{88.3762626647949, -88.3762626647949, -87.68311, -87.33655, 0, 0.34657359, -0.34657359, 1.0397208, 87.9890} {
			for d := -40; d < 40; d += 8 {
				for j := range x {
					u := max(0, int32(math.Float32bits(v)&^(1<<31))+int32(d+j))
					x[j] = float32(math.Copysign(float64(math.Float32frombits(uint32(u))), float64(v)))
				}
				portCheck(t, rec, im, fmt.Sprint("near", i), d&15/8, &x)
			}
		}
	})
}

// TestPortRange walks through the bit patterns of all float32 values.
func TestPortRange(t *testing.T) {
	step := uint64(1<<16 + 1)
	if !testing.Short() {
		step = 1<<11 + 1
	}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		var x, y [8]float32
		for u := uint64(0); u < 1<<32; u += 8 * step {
			for j := range x {
				x[j] = math.Float32frombits(uint32(u + uint64(j)*step))
			}
			im.Fn(x[:], y[:])
			for j, v := range x {
				if want := refExp(v); y[j] != want {
					t.Fatalf("%s: exp(%v = %#08x) = %v want %v", im.Name, v, math.Float32bits(v), y[j], want)
				}
				// the reference itself against the standard library
				if e := math.Exp(float64(v)); v > -87.3 && v < 88.37 && math.Abs(float64(y[j])-e) > 3e-7*e {
					t.Fatalf("exp(%v) = %v is far from %v", v, y[j], e)
				}
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{8, 1024} {
		x, y := make([]float32, n), make([]float32, n)
		rng := golden.NewRand(1)
		for i := range x {
			x[i] = float32(golden.Between(rng, -10, 10))
		}
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, 4*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				for j := 0; j < n; j += 8 {
					fn(x[j:], y[j:])
				}
			}
		})
		golden.Ref(b, "go", label, 4*n, func(N int) {
			for i := 0; i < N; i++ {
				for j, v := range x {
					y[j] = refExp(v)
				}
			}
		})
		golden.Ref(b, "std", label, 4*n, func(N int) {
			for i := 0; i < N; i++ {
				for j, v := range x {
					y[j] = float32(math.Exp(float64(v)))
				}
			}
		})
	}
}
