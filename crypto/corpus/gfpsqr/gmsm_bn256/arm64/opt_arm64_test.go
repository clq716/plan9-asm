package bn256

import (
	"fmt"
	"math/big"
	"testing"

	upstream "plan9asm/crypto/corpus/gfpsqr/gmsm_bn256/arm64/upstream"
	"plan9asm/crypto/internal/check"
)

type optFn = func(res, in *gfP, n int)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialGfpSqr)},
	{Name: "opt", Fn: gfpSqr},
}

func toBig(x *gfP) *big.Int {
	r := new(big.Int)
	for i := 3; i >= 0; i-- {
		r.Lsh(r, 64)
		r.Or(r, new(big.Int).SetUint64(x[i]))
	}
	return r
}

var (
	bigP    = toBig((*gfP)(&p2))
	bigRinv = new(big.Int).ModInverse(new(big.Int).Lsh(big.NewInt(1), 256), bigP)
)

// ref squares x n times in the Montgomery domain: x*x/2^256 mod p.
func ref(x *gfP, n int) gfP {
	v := toBig(x)
	for i := 0; i < n; i++ {
		v.Mul(v, v)
		v.Mul(v, bigRinv)
		v.Mod(v, bigP)
	}
	var r gfP
	for i := 0; i < 4; i++ {
		r[i] = new(big.Int).Rsh(v, uint(64*i)).Uint64()
	}
	return r
}

// value returns a field element below p: random, or an edge value.
func value(rng interface{ Uint64() uint64 }, kind int) gfP {
	var x gfP
	switch kind {
	case 0:
		for {
			for i := range x {
				x[i] = rng.Uint64()
			}
			x[3] %= p2[3] + 1
			if toBig(&x).Cmp(bigP) < 0 {
				return x
			}
		}
	case 1:
		e := []gfP{{}, {1}, {p2[0] - 1, p2[1], p2[2], p2[3]}, {p2[0] - 2, p2[1], p2[2], p2[3]},
			{^uint64(0), ^uint64(0), ^uint64(0), p2[3] - 1}, {0, 0, 0, p2[3] - 1}, {^uint64(0), 0, 0, 0}}
		return e[rng.Uint64()%uint64(len(e))]
	}
	return x
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for _, n := range []int{1, 2, 3, 5, 16} {
			for k := 0; k < 60; k++ {
				x := value(rng, k%2)
				res := check.New[gfP](k)
				in := check.New[gfP](k + 1)
				*in = x
				c := rec.Case(im.Name, fmt.Sprint("n", n), x, n)
				im.Fn(res, in, n)
				c.Out(*res, *in)
				if want := ref(&x, n); *res != want {
					t.Fatalf("%s n=%d x=%x: got %x want %x", im.Name, n, x, *res, want)
				}
			}
			for k := 0; k < 20; k++ { // in place
				x := value(rng, k%2)
				in := check.New[gfP](k)
				*in = x
				c := rec.Case(im.Name, fmt.Sprint("inplace n", n), x, n)
				im.Fn(in, in, n)
				c.Out(*in)
				if want := ref(&x, n); *in != want {
					t.Fatalf("%s in place n=%d x=%x: got %x want %x", im.Name, n, x, *in, want)
				}
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	rng := check.NewRand(2)
	x := value(rng, 0)
	var res gfP
	for _, n := range []int{1, 16} {
		check.Bench(b, impls, fmt.Sprint("n=", n), 32, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(&res, &x, n)
			}
		})
	}
	check.Bench(b, impls, "chained", 32, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x, &x, 1)
		}
	})
}
