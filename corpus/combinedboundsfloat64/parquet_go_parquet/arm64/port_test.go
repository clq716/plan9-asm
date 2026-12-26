//go:build arm64 || plan9_record

package parquet

import (
	"fmt"
	"math"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(data []float64) (min, max float64)

func refBounds(data []float64) (min, max float64) {
	if len(data) > 0 {
		min, max = data[0], data[0]
		for _, v := range data[1:] {
			if v < min {
				min = v
			}
			if v > max {
				max = v
			}
		}
	}
	return min, max
}

var portSpecial = []float64{math.Copysign(0, -1), 0, math.Inf(1), math.Inf(-1), math.SmallestNonzeroFloat64, -math.SmallestNonzeroFloat64, math.MaxFloat64, -math.MaxFloat64, 1, -1}

// portPositive turns -0 into 0: the sign of a zero result is unspecified.
func portPositive(f float64) float64 {
	if f == 0 {
		return 0
	}
	return f
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		portSweep(t, im, rec, golden.Lens(140, 255, 256, 257, 511, 600))
	})
}

// portSweep checks the given lengths and records them if rec is not nil.
func portSweep(t *testing.T, im golden.Impl[portFn], rec *golden.Recorder, lens []int) {
	rng := golden.NewRand(310)
	for _, n := range lens {
		for k := 0; k < 16; k++ {
			d := golden.Place[float64](k/8+k, n)
			for i := range d {
				switch k % 8 {
				case 0: // random
					d[i] = (rng.Float64() - 0.5) * 1000
				case 1: // a stray zero is below every value
					d[i] = 100 + rng.Float64()
				case 2: // a stray zero is above every value
					d[i] = -100 - rng.Float64()
				case 3: // rising
					d[i] = float64(i) - 7.5
				case 4: // falling
					d[i] = 7.5 - float64(i)
				case 5: // special values
					d[i] = portSpecial[rng.IntN(len(portSpecial))]
				case 6: // only the smallest value: garbage in a maximum shows
					d[i] = math.Inf(-1)
				case 7: // only the largest value: garbage in a minimum shows
					d[i] = math.Inf(1)
				}
			}
			wantLo, wantHi := refBounds(d)
			c := rec.Case(im.Name, fmt.Sprint("n", n), d)
			lo, hi := im.Fn(d)
			lo, hi = portPositive(lo), portPositive(hi)
			if lo != wantLo || hi != wantHi {
				t.Fatalf("%s n=%d k=%d: got %v %v want %v %v", im.Name, n, k, lo, hi, wantLo, wantHi)
			}
			c.Out(lo, hi)
		}
	}
}

// TestPortPosition puts the extremes at every index in turn.
func TestPortPosition(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for _, n := range []int{1, 2, 7, 8, 9, 31, 33, 71, 100} {
			d := golden.Buf[float64](n)
			for _, v := range [][3]float64{{4, 5, 6}, {-6, -5, -4}, {math.Inf(-1), 0, math.Inf(1)}} {
				for i := range d {
					d[i] = v[1]
				}
				for i := range d {
					d[i] = v[0]
					lo, hi := im.Fn(d)
					d[i] = v[2]
					lo2, hi2 := im.Fn(d)
					if d[i] = v[1]; lo != v[0] || hi2 != v[2] || n > 1 && (hi != v[1] || lo2 != v[1]) {
						t.Fatalf("%s n=%d: extreme at %d is missed: %v %v, %v %v", im.Name, n, i, lo, hi, lo2, hi2)
					}
				}
			}
		}
	})
}

var portSink float64

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{4, 15, 64, 1024, 65536} {
		d := make([]float64, n)
		golden.FillF64(golden.NewRand(2), d, false)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, 8*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				lo, hi := fn(d)
				portSink += lo + hi
			}
		})
		golden.Ref(b, "go", label, 8*n, func(N int) {
			for i := 0; i < N; i++ {
				lo, hi := refBounds(d)
				portSink += lo + hi
			}
		})
	}
}
