package bn256

import (
	"fmt"
	"math/bits"
	"math/rand/v2"
	"testing"

	upstream "plan9asm/crypto/corpus/gfpsub/bn256_shared/arm64/quorum_and_go_wallet_sdk_bn256/upstream"
	"plan9asm/crypto/internal/check"
)

type optFn = func(c, a, b *gfP)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialGfpSub)},
	{Name: "opt", Fn: gfpSub},
}

// ref is a-b modulo 2^256, plus p if a < b, for any 256-bit inputs.
func ref(a, b *gfP) (c gfP) {
	var w, y uint64
	for i := range c {
		c[i], w = bits.Sub64(a[i], b[i], w)
	}
	for i := range c {
		c[i], y = bits.Add64(c[i], p2[i]&-w, y)
	}
	return
}

func value(rng *rand.Rand, kind int) (x gfP) {
	check.FillEdge(rng, x[:])
	switch kind {
	case 0: // below p
		x[3] %= p2[3]
	case 1:
		x = p2
		var w uint64
		x[0], w = bits.Sub64(x[0], uint64(rng.IntN(3)), 0) // p, p-1 or p-2
		for i := 1; i < 4; i++ {
			x[i], w = bits.Sub64(x[i], 0, w)
		}
	case 2:
		x = gfP{uint64(rng.IntN(3))}
	}
	return
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for k := range 1500 {
			a, b, c := check.New[gfP](k), check.New[gfP](k+1), check.New[gfP](k/2)
			*a, *b = value(rng, rng.IntN(4)), value(rng, rng.IntN(4))
			switch k % 8 {
			case 0: // a-b is 0, or a borrow runs through all words
				*b = *a
				b[rng.IntN(4)] += uint64(rng.IntN(2))
			case 1: // only the upper words are equal
				b[3], b[2] = a[3], a[2]
			case 2:
				c = a
			case 3:
				c = b
			case 4:
				b = a
			}
			want, x, y := ref(a, b), *a, *b
			cs := rec.Case(im.Name, fmt.Sprint("alias=", k%8 >= 2 && k%8 < 5), a, b)
			im.Fn(c, a, b)
			if *c != want {
				t.Fatalf("%s k=%d: %x - %x = %x, want %x", im.Name, k, x, y, *c, want)
			}
			if c != a && *a != x || c != b && *b != y {
				t.Fatalf("%s k=%d: an input was changed", im.Name, k)
			}
			cs.Out(c)
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	rng := check.NewRand(7)
	var x, y [16]gfP
	for i := range x {
		x[i], y[i] = value(rng, 0), value(rng, 0)
	}
	var z gfP
	check.Bench(b, impls, "independent", 0, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(&z, &x[i%16], &y[i%16])
		}
	})
	check.Bench(b, impls, "chained", 0, func(fn optFn, N int) {
		u := x[0]
		for i := 0; i < N; i++ {
			fn(&u, &u, &y[i%16])
		}
	})
	check.Bench(b, impls, "chained-second", 0, func(fn optFn, N int) {
		u := x[0]
		for i := 0; i < N; i++ {
			fn(&u, &y[i%16], &u)
		}
	})
}
