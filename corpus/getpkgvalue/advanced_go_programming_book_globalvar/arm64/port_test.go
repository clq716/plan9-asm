//go:build arm64 || plan9_record

package globalvar

import (
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func() int

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		vals := make([]int, 200)
		golden.Fill(rng, vals[:100])
		golden.FillEdge(rng, vals[100:])
		for i, v := range vals {
			gopkgValue = v
			c := rec.Case(im.Name, []string{"random", "edge"}[i/100], v)
			got := im.Fn()
			if got != v || gopkgValue != v {
				t.Fatalf("%s: got %d and left %d, want %d", im.Name, got, gopkgValue, v)
			}
			c.Out(got)
		}
	})
}

var portSink int

func BenchmarkPort(b *testing.B) {
	golden.Bench(b, impls, "call", 0, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			portSink += fn()
		}
	})
	golden.Ref(b, "go", "call", 0, func(N int) {
		for i := 0; i < N; i++ {
			portSink += gopkgValue
		}
	})
}
