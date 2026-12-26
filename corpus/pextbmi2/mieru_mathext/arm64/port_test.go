//go:build arm64 || plan9_record

package mathext

import (
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(x, mask uint64) uint64

// refPext is the definition: the bit of x at the k-th set position of mask
// becomes bit k.
func refPext(x, mask uint64) uint64 {
	var r uint64
	k := 0
	for p := 0; p < 64; p++ {
		if mask>>p&1 != 0 {
			r |= x >> p & 1 << k
			k++
		}
	}
	return r
}

// refLoop is the usual portable version: one step per set bit of mask.
func refLoop(x, mask uint64) uint64 {
	var r uint64
	for k := 0; mask != 0; mask &= mask - 1 {
		r |= x >> (uint(bits.TrailingZeros64(mask)) & 63) & 1 << (k & 63)
		k++
	}
	return r
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		try := func(group string, x, mask uint64) {
			want := refPext(x, mask)
			c := rec.Case(im.Name, group, x, mask)
			got := im.Fn(x, mask)
			if got != want {
				t.Fatalf("%s x=%#x mask=%#x: got %#x want %#x", im.Name, x, mask, got, want)
			}
			c.Out(got)
		}
		for _, x := range []uint64{0, 1, 1 << 63, ^uint64(0), 0xaaaaaaaaaaaaaaaa, 0x0123456789abcdef} {
			for _, mask := range []uint64{0, ^uint64(0), 0x5555555555555555, 0xaaaaaaaaaaaaaaaa, 0x3333333333333333, 0x00ff00ff00ff00ff, 0xffffffff, 0xffffffff00000000} {
				try("pattern", x, mask)
			}
		}
		for i := 0; i < 64; i++ {
			// one set bit, one clear bit, runs from either end: every shift distance
			for _, mask := range []uint64{1 << i, ^(uint64(1) << i), 1<<i - 1, -(uint64(1) << i)} {
				try("position", rng.Uint64(), mask)
				try("position", ^uint64(0), mask)
			}
		}
		for i := 0; i < 400; i++ {
			mask := rng.Uint64()
			for k := i % 5; k > 0; k-- { // sparse and dense masks
				if i%2 == 0 {
					mask &= rng.Uint64()
				} else {
					mask |= rng.Uint64()
				}
			}
			try(fmt.Sprint("random", i%10), rng.Uint64(), mask)
		}
	})
}

// TestPortBytes tries every mask byte at every position with every number of mask
// bits below it: the tables and shifts of the kernel depend on nothing else.
func TestPortBytes(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(2)
		for at := 0; at < 64; at += 8 {
			for below := 0; below <= at; below++ {
				for m := uint64(0); m < 256; m++ {
					mask := m<<at | (1<<below-1)<<rng.IntN(at-below+1)
					if at < 56 {
						mask |= rng.Uint64() << (at + 8)
					}
					x := rng.Uint64()
					if got, want := im.Fn(x, mask), refPext(x, mask); got != want {
						t.Fatalf("%s x=%#x mask=%#x: got %#x want %#x", im.Name, x, mask, got, want)
					}
				}
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	const n = 4096 // different masks, so that the loop exit of the portable version is not learned
	for _, k := range []struct {
		name string
		and  int
	}{{"bits4", 4}, {"bits16", 2}, {"bits32", 1}, {"bits56", -2}} {
		rng := golden.NewRand(2)
		masks := make([]uint64, n)
		for i := range masks {
			m := rng.Uint64()
			for j := 1; j < k.and; j++ {
				m &= rng.Uint64()
			}
			for j := 0; j < -k.and; j++ {
				m |= rng.Uint64()
			}
			masks[i] = m
		}
		// Every call depends on the result of the previous one: this measures the latency.
		golden.Bench(b, impls, k.name, 0, func(fn portFn, N int) {
			x := uint64(1)
			for i := 0; i < N; i++ {
				x = fn(x+0x9e3779b97f4a7c15, masks[i%n])
			}
			portSink = x
		})
		golden.Ref(b, "go", k.name, 0, func(N int) {
			x := uint64(1)
			for i := 0; i < N; i++ {
				x = refLoop(x+0x9e3779b97f4a7c15, masks[i%n])
			}
			portSink = x
		})
	}
}

var portSink uint64
