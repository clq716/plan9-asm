//go:build arm64 || plan9_record

package parquet

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(data []int64) int64

func refReduce(data []int64) int64 {
	if len(data) == 0 {
		return 0
	}
	m := data[0]
	for _, v := range data[1:] {
		if v > m {
			m = v
		}
	}
	return m
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(140, 255, 256, 257, 1000) {
			for k := 0; k < 12; k++ {
				d := golden.Place[int64](k/6+k, n)
				switch k % 6 {
				case 0:
					golden.Fill(rng, d)
				case 1:
					golden.FillEdge(rng, d)
				case 2: // a stray zero or garbage value would win
					for i := range d {
						d[i] = -100 - int64(i%9)
					}
				case 3:
					for i := range d {
						d[i] = int64(i) + 7
					}
				case 4:
					for i := range d {
						d[i] = int64(n-i) + 7
					}
				case 5: // the least extreme value: anything else that slips in wins
					for i := range d {
						d[i] = math.MinInt64
					}
				}
				c := rec.Case(im.Name, fmt.Sprint("n", n), d)
				got := im.Fn(d)
				if want := refReduce(d); got != want {
					t.Fatalf("%s n=%d k=%d: got %v want %v", im.Name, n, k, got, want)
				}
				c.Out(got)
			}
		}
	})
}

// TestPortPosition puts the extreme at every index in turn.
func TestPortPosition(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for _, n := range []int{1, 2, 7, 8, 9, 31, 33, 71, 100} {
			d := golden.Buf[int64](n)
			for _, v := range [][2]int64{{-1, 0}, {4, 5}, {math.MinInt64, math.MinInt64 + 1}, {math.MaxInt64 - 1, math.MaxInt64}} {
				for i := range d {
					d[i] = v[0]
				}
				for i := range d {
					d[i] = v[1]
					if got := im.Fn(d); got != v[1] {
						t.Fatalf("%s n=%d: %v at %d among %v is missed, got %v", im.Name, n, v[1], i, v[0], got)
					}
					d[i] = v[0]
				}
			}
		}
	})
}

var portSink int64

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{4, 15, 64, 1024, 65536} {
		d := make([]int64, n)
		golden.Fill(golden.NewRand(2), d)
		label, bytes := fmt.Sprint("n=", n), 8*n
		golden.Bench(b, impls, label, bytes, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				portSink += fn(d)
			}
		})
		golden.Ref(b, "go", label, bytes, func(N int) {
			for i := 0; i < N; i++ {
				portSink += refReduce(d)
			}
		})
		golden.Ref(b, "std", label, bytes, func(N int) {
			for i := 0; i < N; i++ {
				portSink += slices.Max(d)
			}
		})
	}
}
