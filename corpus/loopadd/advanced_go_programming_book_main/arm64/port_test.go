//go:build arm64 || plan9_record

package main

import (
	"fmt"
	"math"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(cnt, v0, step int) int

func refLoopAdd(cnt, v0, step int) int {
	sum := 0
	for i := 0; i < cnt; i++ {
		sum += v0
		v0 += step
	}
	return sum
}

// refClosed is the best plain Go version.
func refClosed(cnt, v0, step int) int {
	c := max(cnt, 0)
	return c*v0 + (c>>1)*((c-1)|1)*step
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		try := func(group string, cnt, v0, step int) {
			t.Helper()
			c := rec.Case(im.Name, group, cnt, v0, step)
			got := im.Fn(cnt, v0, step)
			if want := refLoopAdd(cnt, v0, step); got != want {
				t.Fatalf("%s(%v): got %d want %d", im.Name, []any{cnt, v0, step}, got, want)
			}
			c.Out(got)
		}
		edge := []int{0, 1, -1, 3, 77, -77, 1 << 32, math.MaxInt, math.MinInt}
		for _, cnt := range []int{math.MinInt, math.MinInt + 1, -1 << 32, -2, -1, 0, 1, 2, 3, 4, 5, 33, 100} {
			for _, v0 := range edge {
				for _, step := range edge {
					try(fmt.Sprint("cnt", cnt), cnt, v0, step)
				}
			}
		}
		for i := 0; i < 300; i++ {
			try(fmt.Sprint("i", i/10), rng.IntN(400)-20, int(rng.Uint64()), int(rng.Uint64()))
		}
	})
}

var portSink int

func BenchmarkPort(b *testing.B) {
	golden.Bench(b, impls, "call", 0, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			portSink += fn(100, i, 3)
		}
	})
	golden.Ref(b, "go", "call", 0, func(N int) {
		for i := 0; i < N; i++ {
			portSink += refClosed(100, i, 3)
		}
	})
	golden.Ref(b, "loop", "call", 0, func(N int) {
		for i := 0; i < N; i++ {
			portSink += refLoopAdd(100, i, 3)
		}
	})
}
