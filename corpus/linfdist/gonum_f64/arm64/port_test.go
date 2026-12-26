//go:build arm64 || plan9_record

// Origin: portGo from gonum/gonum, internal/asm/f64/stubs_noasm.go (BSD-3-Clause).

package f64

import (
	"fmt"
	"math"
	"math/rand/v2"
	"runtime"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(s, t []float64) float64

// refLinf is the definition, including the NaN rule of the original: even and
// odd positions have separate maxima, a NaN replaces the maximum and is
// replaced by the next value, and the odd maximum counts only if it is larger.
func refLinf(s, t []float64) float64 {
	var m [2]float64
	for i := range min(len(s), len(t)) {
		if d := math.Abs(t[i] - s[i]); !(m[i%2] > d) {
			m[i%2] = d
		}
	}
	if m[1] > m[0] {
		return m[1]
	}
	return m[0]
}

func portFill(r *rand.Rand, d []float64) {
	for i := range d {
		d[i] = 50 - float64(100*r.Float64())
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(9)
		for _, n := range golden.Lens(70, 128, 300) {
			for k := 0; k < 12; k++ {
				extra := []int{0, 0, 1, 5}[rng.IntN(4)] // the shorter slice counts
				u, v := extra*rng.IntN(2), extra
				if u > 0 {
					v = 0
				}
				x, y := golden.Place[float64](k, n+u), golden.Place[float64](k+k/2, n+v)
				portFill(rng, x)
				portFill(rng, y)
				for i := n; i < len(x); i++ {
					x[i] = 1e9
				}
				for i := n; i < len(y); i++ {
					y[i] = 1e9
				}
				if n > 0 {
					i := rng.IntN(n)
					switch k {
					case 4: // equal slices: +0
						copy(x, y[:n])
					case 5:
						x[i] = math.Inf(1)
					case 6:
						y[i] = math.Inf(1)
					case 7:
						golden.FillF64(rng, x, true)
						golden.FillF64(rng, y, true)
					case 8: // NaN at the end survives
						x[n-1] = math.NaN()
					case 9: // the last value of the odd lane
						x[(n-1)/2*2] = math.NaN()
						x[max(0, n/2*2-1)] = math.NaN()
					case 10: // some NaNs, some from Inf-Inf
						for range 1 + n/4 {
							x[rng.IntN(n)] = math.NaN()
							i := rng.IntN(n)
							x[i], y[i] = math.Inf(-1), math.Inf(-1)
						}
					case 11: // NaN everywhere but in one place
						for j := range n {
							if j != i {
								y[j] = math.NaN()
							}
						}
					}
				}
				want := refLinf(x, y)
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

// TestPortPosition moves the largest difference, with both signs, and a NaN
// followed by it through all positions.
func TestPortPosition(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for _, n := range golden.Lens(50, 100) {
			x, y := golden.Buf[float64](n), golden.Buf[float64](n)
			for i := range x {
				x[i], y[i] = float64(i%5), float64(i%3)
			}
			for i := range x {
				for _, v := range []float64{1000, -1000, math.NaN()} {
					old := x[i]
					x[i] = v
					if got, want := im.Fn(x, y), refLinf(x, y); !golden.Same(got, want) {
						t.Fatalf("%s n=%d: %v at %d: got %v want %v", im.Name, n, v, i, got, want)
					}
					x[i] = old
				}
			}
		}
	})
}

// TestPortZero has zeros of all signs: the distance is 0. Its sign on amd64
// depends on the signs of the inputs, here it is always +0.
func TestPortZero(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(12)
		for _, n := range golden.Lens(40) {
			for k := 0; k < 4; k++ {
				x, y := golden.Buf[float64](n), golden.Buf[float64](n)
				for i := range x {
					x[i] = math.Copysign(0, float64(rng.IntN(2)*2-1))
					y[i] = math.Copysign(0, float64(rng.IntN(2)*2-1))
					if k == 0 {
						x[i], y[i] = math.Copysign(0, -1), 0
					}
				}
				if got := im.Fn(x, y); got != 0 || runtime.GOARCH == "arm64" && math.Signbit(got) {
					t.Fatalf("%s n=%d: got %v (sign bit %v) want 0", im.Name, n, got, math.Signbit(got))
				}
			}
		}
	})
}

var portSink float64

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{3, 8, 31, 128, 2048, -128, -2048} {
		label, nan := fmt.Sprint("n=", n), n < 0
		if nan {
			n = -n
			label = fmt.Sprint("NaN n=", n)
		}
		rng := golden.NewRand(1)
		x, y := make([]float64, n), make([]float64, n)
		portFill(rng, x)
		portFill(rng, y)
		if nan {
			x[n/2] = math.NaN()
		}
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

// portGo is the plain Go version of gonum.
func portGo(s, t []float64) float64 {
	if len(s) == 0 {
		return 0
	}
	norm := math.Abs(t[0] - s[0])
	for i, v := range s[1:] {
		absDiff := math.Abs(t[i+1] - v)
		if absDiff > norm || math.IsNaN(norm) {
			norm = absDiff
		}
	}
	return norm
}

// TestPortAfterNaN puts the maximum of a lane right behind a NaN, so that every
// element of the second pass decides the result once.
func TestPortAfterNaN(t *testing.T) {
	golden.Require(t, impls)
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(13)
		for _, n := range []int{3, 15, 16, 17, 31, 33, 50} {
			for i := 0; i+2 < n; i++ {
				for _, big := range []float64{1000, -1000} {
					x, y := golden.Buf[float64](n), golden.Buf[float64](n)
					portFill(rng, x)
					portFill(rng, y)
					x[i], x[i+2] = math.NaN(), big
					if i > 1 {
						x[i-2] = 5000 // lost, because the NaN replaces it
					}
					if got, want := im.Fn(x, y), refLinf(x, y); !golden.Same(got, want) {
						t.Fatalf("%s n=%d: NaN at %d: got %v want %v", im.Name, n, i, got, want)
					}
				}
			}
		}
	})
}
