//go:build arm64 || plan9_record

package instr

import (
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(s []int64) int64

func refSum(s []int64) (sum int64) {
	for _, v := range s {
		sum += v
	}
	return sum
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(70, 127, 128, 129, 1000) {
			for k := 0; k < 4; k++ {
				x := golden.Place[int64](k, n)
				switch k {
				case 0, 1:
					golden.Fill(rng, x)
				case 2: // wraps around often
					golden.FillEdge(rng, x)
				case 3: // no carry out of any lane, every element counts
					for i := range x {
						x[i] = int64(i + 1)
					}
				}
				c := rec.Case(im.Name, fmt.Sprint("n", n), x)
				got := im.Fn(x)
				if want := refSum(x); got != want {
					t.Fatalf("%s n=%d k=%d: got %d want %d", im.Name, n, k, got, want)
				}
				c.Out(got)
			}
		}
	})
}

var portSink int64

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{3, 15, 64, 1024, 16384} {
		x := make([]int64, n)
		golden.Fill(golden.NewRand(2), x)
		label, bytes := fmt.Sprint("n=", n), 8*n
		golden.Bench(b, impls, label, bytes, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				portSink += fn(x)
			}
		})
		golden.Ref(b, "go", label, bytes, func(N int) {
			for i := 0; i < N; i++ {
				portSink += refSum(x)
			}
		})
	}
}
