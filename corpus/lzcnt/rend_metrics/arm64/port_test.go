//go:build arm64 || plan9_record

package metrics

import (
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(x uint64) uint64

func reflzcnt(x uint64) uint64 {
	n := uint64(0)
	for n < 64 && x>>(63-n)&1 == 0 {
		n++
	}
	return n
}

// refFast is the best plain Go version.
func refFast(x uint64) uint64 { return uint64(bits.LeadingZeros64(x)) }

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		try := func(group string, x uint64) {
			t.Helper()
			c := rec.Case(im.Name, group, x)
			got := im.Fn(x)
			if want := reflzcnt(x); got != want {
				t.Fatalf("%s(%v): got %d want %d", im.Name, []any{x}, got, want)
			}
			c.Out(got)
		}
		try("edge", 0)
		for i := 0; i < 64; i++ {
			one := uint64(1) << i
			for _, v := range []uint64{one, one - 1, -one, ^one, one | 1, one | 1<<63} {
				try("bits", uint64(v))
			}
		}
		for i := 0; i < 400; i++ {
			try(fmt.Sprint("i", i/10), uint64(uint64(rng.Uint64())>>rng.IntN(64)))
			try(fmt.Sprint("i", i/10), uint64(uint64(rng.Uint64())<<rng.IntN(64)))
		}
	})
}

var portSink uint64

func BenchmarkPort(b *testing.B) {
	x, rng := make([]uint64, 4096), golden.NewRand(2)
	for i := range x {
		x[i] = uint64(rng.Uint64() >> rng.IntN(64))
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
