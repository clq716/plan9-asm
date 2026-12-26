//go:build arm64 || plan9_record

package instr

import (
	"fmt"
	"math"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(n, m int64) int64

func refAdd2(n, m int64) int64 {
	return n + m
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		try := func(group string, n, m int64) {
			t.Helper()
			c := rec.Case(im.Name, group, n, m)
			got := im.Fn(n, m)
			if want := refAdd2(n, m); got != want {
				t.Fatalf("%s(%v): got %d want %d", im.Name, []any{n, m}, got, want)
			}
			c.Out(got)
		}
		edge := []int64{0, 1, -1, 2, -2, 77, 1 << 31, 1<<32 - 1, 1 << 32, -1 << 32, 1 << 62, math.MaxInt64 - 1, math.MaxInt64, math.MinInt64, math.MinInt64 + 1}
		for _, x := range edge {
			for _, y := range edge {
				try(fmt.Sprint("a", x), x, y)
			}
		}
		for i := 0; i < 400; i++ {
			try(fmt.Sprint("i", i/10), rng.Int64()<<rng.IntN(64), int64(rng.Uint64())>>rng.IntN(64))
		}
	})
}

var portSink int64

func BenchmarkPort(b *testing.B) {
	golden.Bench(b, impls, "call", 0, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			portSink += fn(int64(i), 77)
		}
	})
	golden.Ref(b, "go", "call", 0, func(N int) {
		for i := 0; i < N; i++ {
			portSink += refAdd2(int64(i), 77)
		}
	})
}
