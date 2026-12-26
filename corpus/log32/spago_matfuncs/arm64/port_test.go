//go:build arm64 || plan9_record

// Origin: the polynomial from nlpodyssey/spago, mat/internal/matfuncs/log_amd64.s (BSD-2-Clause).

package matfuncs

import (
	"fmt"
	"math"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(x, y []float32)

// refLog is the single precision log of the Cephes library for one value, with
// the special cases of the original. Each product is converted, so that no
// compiler fuses it with a sum.
func refLog(x float32) float32 {
	if x <= 0 {
		return math.Float32frombits(0xffffffff)
	}
	if !(x > 0x1p-126) { // also NaN
		x = 0x1p-126
	}
	m, exp := float32(0.5), 129 // for +Inf
	if x <= math.MaxFloat32 {
		f, k := math.Frexp(float64(x))
		m, exp = float32(f), k
	}
	if m < 0.707106781186547524 {
		m, exp = m+m, exp-1
	}
	m--
	e := float32(exp)
	z := float32(m * m)
	p := float32(7.0376836292e-2)
	for _, c := range [8]float32{-1.1514610310e-1, 1.1676998740e-1, -1.2420140846e-1, 1.4249322787e-1, -1.6668057665e-1, 2.0000714765e-1, -2.4999993993e-1, 3.3333331174e-1} {
		p = float32(p*m) + c
	}
	p = float32(float32(p*m) * z)
	p += float32(e * -2.12194440e-4)
	p -= float32(z * 0.5)
	return m + p + float32(e*0.693359375)
}

// portBits makes the payload of a NaN part of the comparison.
func portBits(x []float32) []uint32 {
	b := make([]uint32, len(x))
	for i, v := range x {
		b[i] = math.Float32bits(v)
	}
	return b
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
		want[i] = refLog(v)
	}
	c := rec.Case(im.Name, group, x)
	im.Fn(x, y)
	for i, v := range in {
		if math.Float32bits(y[i]) != math.Float32bits(want[i]) {
			t.Fatalf("%s: log(%v = %#08x) = %v want %v", im.Name, v, math.Float32bits(v), y[i], want[i])
		}
	}
	c.Out(y, portBits(y))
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
				lim := []float64{2, 1000}[i%4-2]
				for j := range x {
					x[j] = float32(golden.Between(rng, 0, lim))
				}
			}
			portCheck(t, rec, im, fmt.Sprint("random", i/40), i/4, &x)
		}
		// around the limits, one, and the places where the exponent changes
		for i, v := range []float32{0, -0x1p-126, 0x1p-126, 0.70710678, 1, 1.41421356, 0.5, 2, 0x1.6a09e6p-120, math.MaxFloat32, float32(math.Inf(1))} {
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
				if want := refLog(v); math.Float32bits(y[j]) != math.Float32bits(want) {
					t.Fatalf("%s: log(%v = %#08x) = %v want %v", im.Name, v, math.Float32bits(v), y[j], want)
				}
				// the reference itself against the standard library
				if e := math.Log(float64(v)); v >= 0x1p-126 && v <= math.MaxFloat32 && math.Abs(float64(y[j])-e) > 3e-7*math.Abs(e) {
					t.Fatalf("log(%v) = %v is far from %v", v, y[j], e)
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
			x[i] = float32(golden.Between(rng, 0, 10))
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
					y[j] = refLog(v)
				}
			}
		})
		golden.Ref(b, "std", label, 4*n, func(N int) {
			for i := 0; i < N; i++ {
				for j, v := range x {
					y[j] = float32(math.Log(float64(v)))
				}
			}
		})
	}
}
