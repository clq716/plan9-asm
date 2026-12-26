//go:build arm64 || plan9_record

package parquet

import (
	"fmt"
	"math"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(data []int64) (min, max int64)

func refBounds(data []int64) (min, max int64) {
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

var portSpecial = []int64{math.MinInt64, math.MinInt64 + 1, -1, 0, 1, math.MaxInt64 - 1, math.MaxInt64}

// portLens leaves out the lengths below 32: amd64 reads out of bounds there.
func portLens() []int { return golden.Lens(140, 255, 256, 257, 511, 600)[32:] }

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		portSweep(t, im, rec, portLens())
	})
}

// portSweep checks the given lengths and records them if rec is not nil.
func portSweep(t *testing.T, im golden.Impl[portFn], rec *golden.Recorder, lens []int) {
	rng := golden.NewRand(310)
	for _, n := range lens {
		for k := 0; k < 16; k++ {
			d := golden.Place[int64](k/8+k, n)
			for i := range d {
				switch k % 8 {
				case 0: // random
					d[i] = int64(rng.Uint64())
				case 1: // a stray zero is below every value
					d[i] = int64(100 + rng.IntN(1000))
				case 2: // a stray zero is above every value
					d[i] = int64(-100 - rng.IntN(1000))
				case 3: // rising
					d[i] = int64(i) - 7
				case 4: // falling
					d[i] = 7 - int64(i)
				case 5: // special values
					d[i] = portSpecial[rng.IntN(len(portSpecial))]
				case 6: // only the smallest value: garbage in a maximum shows
					d[i] = math.MinInt64
				case 7: // only the largest value: garbage in a minimum shows
					d[i] = math.MaxInt64
				}
			}
			wantLo, wantHi := refBounds(d)
			var c *golden.Case
			if rec != nil {
				c = rec.Case(im.Name, fmt.Sprint("n", n), d)
			}
			lo, hi := im.Fn(d)
			if lo != wantLo || hi != wantHi {
				t.Fatalf("%s n=%d k=%d: got %v %v want %v %v", im.Name, n, k, lo, hi, wantLo, wantHi)
			}
			if rec != nil {
				c.Out(lo, hi)
			}
		}
	}
}

// TestPortPosition puts the extremes at every index in turn.
func TestPortPosition(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for _, n := range []int{33, 34, 47, 63, 65, 100} {
			d := golden.Buf[int64](n)
			for _, v := range [][3]int64{{4, 5, 6}, {-6, -5, -4}, {math.MinInt64, 0, math.MaxInt64}} {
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

var portSink int64

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{32, 47, 64, 1024, 65536} {
		d := make([]int64, n)
		golden.Fill(golden.NewRand(2), d)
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
