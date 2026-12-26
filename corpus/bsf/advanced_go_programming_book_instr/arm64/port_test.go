//go:build arm64 || plan9_record

package instr

import (
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(n int64) int

func refBSF(n int64) int {
	for i := 0; i < 64; i++ {
		if n>>i&1 != 0 {
			return i
		}
	}
	return -1
}

// refFast is the best plain Go version.
func refFast(n int64) int {
	if n == 0 {
		return -1
	}
	return bits.TrailingZeros64(uint64(n))
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		try := func(group string, n int64) {
			t.Helper()
			c := rec.Case(im.Name, group, n)
			got := im.Fn(n)
			if want := refBSF(n); got != want {
				t.Fatalf("%s(%v): got %d want %d", im.Name, []any{n}, got, want)
			}
			c.Out(got)
		}
		try("edge", 0)
		for i := 0; i < 64; i++ {
			one := uint64(1) << i
			for _, v := range []uint64{one, one - 1, -one, ^one, one | 1, one | 1<<63} {
				try("bits", int64(v))
			}
		}
		for i := 0; i < 400; i++ {
			try(fmt.Sprint("i", i/10), int64(uint64(rng.Uint64())>>rng.IntN(64)))
			try(fmt.Sprint("i", i/10), int64(uint64(rng.Uint64())<<rng.IntN(64)))
		}
	})
}

var portSink int

func BenchmarkPort(b *testing.B) {
	x, rng := make([]int64, 4096), golden.NewRand(2)
	for i := range x {
		x[i] = int64(rng.Uint64() << rng.IntN(64))
	}
	golden.Bench(b, impls, "call", 0, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			portSink += fn(x[i%4096])
		}
	})
	golden.Ref(b, "go", "call", 0, func(N int) {
		for i := 0; i < N; i++ {
			portSink += refFast(x[i%4096])
		}
	})
}
