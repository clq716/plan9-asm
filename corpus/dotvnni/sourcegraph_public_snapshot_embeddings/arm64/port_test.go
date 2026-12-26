//go:build arm64 || plan9_record

package embeddings

import (
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(a, b []int8) int32

const portStep = 64 // granularity of the length

// refDot sums the elements that the original uses.
func refDot(a, b []int8) (sum int32) {
	n := len(a) / portStep * portStep
	a, b = a[:n], b[:n]
	for i, v := range a {
		sum += int32(v) * int32(b[i])
	}
	return sum
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		check := func(a, b []int8) {
			want := refDot(a, b)
			c := rec.Case(im.Name, fmt.Sprint("n", len(a)), a, b)
			got := im.Fn(a, b)
			if got != want {
				t.Fatalf("%s n=%d: got %d want %d", im.Name, len(a), got, want)
			}
			c.Out(got)
		}
		for n := 0; n <= 1088; n += 64 {
			for k := 0; k < 4; k++ {
				a, b := golden.Place[int8](k, n), golden.Place[int8](k+1, n)
				golden.Fill(rng, a)
				golden.Fill(rng, b)
				if k >= 2 { // -128*-128 and the like, and zeros
					golden.FillEdge(rng, a)
					golden.FillEdge(rng, b)
				}
				check(a, b)
			}
		}
		// the sum exceeds 2^31
		a, b := golden.Buf[int8](160000), golden.Buf[int8](160000)
		for i := range a {
			a[i], b[i] = -128, -128
		}
		a[rng.IntN(len(a))] = 5
		check(a, b)
	})
}

var portSink int32

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{64, 128, 384, 1024, 16384} {
		x, y := make([]int8, n), make([]int8, n)
		rng := golden.NewRand(1)
		golden.Fill(rng, x)
		golden.Fill(rng, y)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, 2*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				portSink += fn(x, y)
			}
		})
		golden.Ref(b, "go", label, 2*n, func(N int) {
			for i := 0; i < N; i++ {
				portSink += refDot(x, y)
			}
		})
	}
}
