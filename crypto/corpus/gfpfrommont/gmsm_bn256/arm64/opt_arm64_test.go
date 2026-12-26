package bn256

import (
	"math/big"
	"testing"

	upstream "plan9asm/crypto/corpus/gfpfrommont/gmsm_bn256/arm64/upstream"
	"plan9asm/crypto/internal/check"
)

type optFn = func(res, in *gfP)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialGfpFromMont)},
	{Name: "opt", Fn: gfpFromMont},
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

// ref is x/2^256 mod p for any 256-bit x: the Montgomery reduction gives
// (x + m*p)/2^256 <= p, and one conditional subtraction makes it canonical.
func ref(x *gfP) gfP {
	v := toBig(x)
	v.Mul(v, bigRinv)
	v.Mod(v, bigP)
	var r gfP
	for i := 0; i < 4; i++ {
		r[i] = new(big.Int).Rsh(v, uint(64*i)).Uint64()
	}
	return r
}

func value(rng interface{ Uint64() uint64 }, kind int) gfP {
	var x gfP
	switch kind {
	case 0: // any 256-bit value
		for i := range x {
			x[i] = rng.Uint64()
		}
	case 1:
		e := []gfP{{}, {1}, {p2[0] - 1, p2[1], p2[2], p2[3]}, p2, {p2[0] + 1, p2[1], p2[2], p2[3]},
			{^uint64(0), ^uint64(0), ^uint64(0), ^uint64(0)}, {^uint64(0), ^uint64(0), ^uint64(0), p2[3] - 1},
			{0, 0, 0, p2[3]}, {^uint64(0), 0, 0, 0}, {0, ^uint64(0), 0, 0}}
		return e[rng.Uint64()%uint64(len(e))]
	case 2: // below p
		for i := range x {
			x[i] = rng.Uint64()
		}
		x[3] %= p2[3]
	}
	return x
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for k := 0; k < 300; k++ {
			x := value(rng, k%3)
			res := check.New[gfP](k)
			in := check.New[gfP](k + 1)
			*in = x
			c := rec.Case(im.Name, "fromMont", x)
			im.Fn(res, in)
			c.Out(*res, *in)
			if want := ref(&x); *res != want {
				t.Fatalf("%s x=%x: got %x want %x", im.Name, x, *res, want)
			}
		}
		for k := 0; k < 60; k++ {
			x := value(rng, k%3)
			in := check.New[gfP](k)
			*in = x
			c := rec.Case(im.Name, "inplace", x)
			im.Fn(in, in)
			c.Out(*in)
			if want := ref(&x); *in != want {
				t.Fatalf("%s in place x=%x: got %x want %x", im.Name, x, *in, want)
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	rng := check.NewRand(2)
	x := value(rng, 2)
	var res gfP
	check.Bench(b, impls, "independent", 32, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(&res, &x)
		}
	})
	check.Bench(b, impls, "chained", 32, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x, &x)
		}
	})
}
