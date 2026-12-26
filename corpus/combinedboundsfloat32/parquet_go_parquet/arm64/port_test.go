//go:build arm64 || plan9_record

package parquet

import (
	"fmt"
	"math"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(data []float32) (min, max float32)

func refBounds(data []float32) (min, max float32) {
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

var portSpecial = []float32{float32(math.Copysign(0, -1)), 0, float32(math.Inf(1)), float32(math.Inf(-1)), math.SmallestNonzeroFloat32, -math.SmallestNonzeroFloat32, math.MaxFloat32, -math.MaxFloat32, 1, -1}

// portPositive turns -0 into 0: the sign of a zero result is unspecified.
func portPositive(f float32) float32 {
	if f == 0 {
		return 0
	}
	return f
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(310)
		for _, n := range golden.Lens(140, 255, 256, 257, 511, 600) {
			for k := 0; k < 8; k++ {
				d := golden.Place[float32](k, n)
				for i := range d {
					switch k {
					case 0, 1: // values around 100, so that a stray zero is noticed
						d[i] = 100 + rng.Float32()
					case 2, 3: // and around -100
						d[i] = -100 - rng.Float32()
					case 4:
						d[i] = float32(i) - 7.5
					case 5:
						d[i] = 7.5 - float32(i)
					default:
						d[i] = portSpecial[rng.IntN(len(portSpecial))]
					}
				}
				c := rec.Case(im.Name, fmt.Sprint("n", n), d)
				lo, hi := im.Fn(d)
				lo, hi = portPositive(lo), portPositive(hi)
				wantLo, wantHi := refBounds(d)
				if lo != wantLo || hi != wantHi {
					t.Fatalf("%s n=%d k=%d: got %v %v want %v %v", im.Name, n, k, lo, hi, wantLo, wantHi)
				}
				c.Out(lo, hi)
			}
		}
	})
}

// TestPortPosition puts the extremes at every index in turn.
func TestPortPosition(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for _, n := range []int{1, 2, 7, 8, 9, 31, 33, 71, 100} {
			d := golden.Buf[float32](n)
			for i := range d {
				d[i] = 5
			}
			for i := range d {
				d[i] = 4
				lo, hi := im.Fn(d)
				d[i] = 6
				lo2, hi2 := im.Fn(d)
				if d[i] = 5; lo != 4 || hi2 != 6 || n > 1 && (hi != 5 || lo2 != 5) {
					t.Fatalf("%s n=%d: extreme at %d is missed", im.Name, n, i)
				}
			}
		}
	})
}

var portSink float32

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{4, 15, 64, 1024, 65536} {
		d := make([]float32, n)
		golden.FillF32(golden.NewRand(2), d, false)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, 4*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				lo, hi := fn(d)
				portSink += lo + hi
			}
		})
		golden.Ref(b, "go", label, 4*n, func(N int) {
			for i := 0; i < N; i++ {
				lo, hi := refBounds(d)
				portSink += lo + hi
			}
		})
	}
}
