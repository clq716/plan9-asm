//go:build arm64 || plan9_record

package slice

import (
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(v []int16) int16

func refSum(s []int16) (sum int16) {
	for _, v := range s {
		sum += v
	}
	return sum
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(200, 255, 256, 257, 1000, 5000) {
			for k := 0; k < 4; k++ {
				x := golden.Place[int16](k, n)
				switch k {
				case 0, 1:
					golden.Fill(rng, x)
				case 2: // wraps around often
					golden.FillEdge(rng, x)
				case 3: // no carry out of any lane, every element counts
					for i := range x {
						x[i] = int16(i + 1)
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

var portSink int16

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{3, 15, 64, 1024, 65536} {
		x := make([]int16, n)
		golden.Fill(golden.NewRand(2), x)
		label, bytes := fmt.Sprint("n=", n), 2*n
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
