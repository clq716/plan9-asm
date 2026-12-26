//go:build arm64 || plan9_record

package ifelse

import (
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(ok bool, a, b int) int

func refAsmIf(ok bool, a, b int) int {
	if ok {
		return a
	}
	return b
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		try := func(group string, ok bool, a, b int) {
			t.Helper()
			c := rec.Case(im.Name, group, ok, a, b)
			got := im.Fn(ok, a, b)
			if want := refAsmIf(ok, a, b); got != want {
				t.Fatalf("%s(%v): got %d want %d", im.Name, []any{ok, a, b}, got, want)
			}
			c.Out(got)
		}
		for i := 0; i < 400; i++ {
			a, b := int(rng.Uint64()), int(rng.Uint64())
			try(fmt.Sprint("i", i/10), rng.IntN(2) == 0, a, b)
		}
	})
}

var portSink int

func BenchmarkPort(b *testing.B) {
	ok, rng := make([]bool, 4096), golden.NewRand(2)
	for i := range ok {
		ok[i] = rng.IntN(2) == 0
	}
	golden.Bench(b, impls, "call", 0, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			portSink += fn(ok[i%4096], i, -2)
		}
	})
	golden.Ref(b, "go", "call", 0, func(N int) {
		for i := 0; i < N; i++ {
			portSink += refAsmIf(ok[i%4096], i, -2)
		}
	})
}
