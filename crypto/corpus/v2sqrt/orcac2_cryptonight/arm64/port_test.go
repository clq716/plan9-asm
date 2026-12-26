//go:build arm64 || plan9_record

package cryptonight

import (
	"fmt"
	"math"
	"math/bits"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(in uint64) (out uint64)

// refFirst returns the smallest input whose result is r: with x = 2^64+in,
// r <= 2*sqrt(x)-2^33 means (r+2^33)^2 <= 4x, that is r^2 + r*2^34 <= 4*in.
func refFirst(r uint64) uint64 {
	hi, lo := bits.Mul64(r, r+1<<34)
	lo, c := bits.Add64(lo, 3, 0)
	return (hi+c)<<62 | lo>>2
}

// refSqrt finds the largest r with refFirst(r) <= in by bisection.
func refSqrt(in uint64) (r uint64) {
	for bit := uint64(1) << 31; bit != 0; bit >>= 1 {
		// refFirst(r) does not fit in 64 bits above 3558067407
		if r|bit <= 3558067407 && refFirst(r|bit) <= in {
			r |= bit
		}
	}
	return r
}

// goSqrt takes the root of 2^66+4*in in floating point, for the benchmark. The
// rounding can make it one too large, which refFirst(r) > in shows.
func goSqrt(in uint64) uint64 {
	r := uint64(math.Sqrt(float64(4*float64(in))+1<<66)) - 1<<33
	if (r*r+3)>>2+r<<32 > in {
		r--
	}
	return r
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		check := func(group string, in uint64) {
			want := refSqrt(in)
			c := rec.Case(im.Name, group, in)
			got := im.Fn(in)
			if got != want {
				t.Fatalf("%s v2Sqrt(%#x): got %d want %d", im.Name, in, got, want)
			}
			c.Out(got)
		}
		for _, in := range []uint64{0, 1, 4095, 4096, 1 << 32, 1<<32 + 1, 1<<63 - 1, 1 << 63, 1<<64 - 4096, 1<<64 - 1} {
			check("fixed", in)
		}
		for k := 0; k < 600; k++ {
			check("random", rng.Uint64()>>(rng.Uint32()%64))
			// both sides of the smallest input of a result
			r := 1 + rng.Uint64()>>(32+rng.Uint32()%32)%3558067407
			in := refFirst(r)
			check(fmt.Sprint("below", k%8), in-1)
			check(fmt.Sprint("first", k%8), in)
			check(fmt.Sprint("above", k%8), in+uint64(rng.Uint32()%4096))
		}
	})
}

var sink uint64

func BenchmarkPort(b *testing.B) {
	golden.Bench(b, impls, "independent", 8, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			sink += fn(uint64(i) << 40)
		}
	})
	golden.Ref(b, "go", "independent", 8, func(N int) {
		for i := 0; i < N; i++ {
			sink += goSqrt(uint64(i) << 40)
		}
	})
	golden.Bench(b, impls, "chain", 8, func(fn portFn, N int) {
		x := uint64(3)
		for i := 0; i < N; i++ {
			x = fn(x<<32 + uint64(i))
		}
		sink += x
	})
	golden.Ref(b, "go", "chain", 8, func(N int) {
		x := uint64(3)
		for i := 0; i < N; i++ {
			x = goSqrt(x<<32 + uint64(i))
		}
		sink += x
	})
}
