//go:build arm64 || plan9_record

package min

import (
	"fmt"
	"math"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(a, b int) int

func refAsmMin(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		try := func(group string, a, b int) {
			t.Helper()
			c := rec.Case(im.Name, group, a, b)
			got := im.Fn(a, b)
			if want := refAsmMin(a, b); got != want {
				t.Fatalf("%s(%v): got %d want %d", im.Name, []any{a, b}, got, want)
			}
			c.Out(got)
		}
		edge := []int{0, 1, -1, 2, -2, 77, 1 << 31, 1<<32 - 1, 1 << 32, -1 << 32, 1 << 62, math.MaxInt - 1, math.MaxInt, math.MinInt, math.MinInt + 1}
		for _, x := range edge {
			for _, y := range edge {
				try(fmt.Sprint("a", x), x, y)
			}
		}
		for i := 0; i < 400; i++ {
			try(fmt.Sprint("i", i/10), int(rng.Uint64())>>rng.IntN(64), int(rng.Uint64())>>rng.IntN(64))
		}
	})
}

var portSink int

func BenchmarkPort(b *testing.B) {
	x := make([]int, 4096)
	golden.Fill(golden.NewRand(2), x)
	golden.Bench(b, impls, "call", 0, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			portSink += fn(x[i%4096], x[i*7%4096])
		}
	})
	golden.Ref(b, "go", "call", 0, func(N int) {
		for i := 0; i < N; i++ {
			portSink += min(x[i%4096], x[i*7%4096])
		}
	})
}
