package p751

import (
	"fmt"
	"math/big"
	"math/rand/v2"
	"testing"

	"plan9asm/amd64_arm64_opt/internal/check"
	upstream "plan9asm/amd64_arm64_opt/rdcP751/linux_circl/upstream"
)

type optFn = func(z *Fp, x *FpX2)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialRdcP751)},
	{Name: "opt", Fn: rdcP751},
}

const words = 12

var (
	prime = new(big.Int).Sub(new(big.Int).Mul(new(big.Int).Lsh(big.NewInt(1), 372), new(big.Int).Exp(big.NewInt(3), big.NewInt(239), nil)), big.NewInt(1))
	rmod  = new(big.Int).Lsh(big.NewInt(1), 64*words)
	pinv  = new(big.Int).Neg(new(big.Int).ModInverse(prime, rmod)) // -1/p mod R
)

func toInt(w []uint64) *big.Int {
	v := new(big.Int)
	for i := len(w) - 1; i >= 0; i-- {
		v.Lsh(v, 64).Or(v, new(big.Int).SetUint64(w[i]))
	}
	return v
}

func toWords(v *big.Int, w []uint64) {
	t := new(big.Int).Set(v)
	m := new(big.Int).SetUint64(^uint64(0))
	for i := range w {
		w[i] = new(big.Int).And(t, m).Uint64()
		t.Rsh(t, 64)
	}
}

// ref is the Montgomery reduction (x + m*p) / R mod R with m = -x/p mod R.
func ref(x []uint64) []uint64 {
	v := toInt(x[:2*words])
	m := new(big.Int).Mul(v, pinv)
	m.Mod(m, rmod)
	m.Mul(m, prime).Add(m, v).Rsh(m, 64*words).Mod(m, rmod)
	out := make([]uint64, words)
	toWords(m, out)
	return out
}

// input returns test value number k: 2*words limbs of x for the reduction.
func input(rng *rand.Rand, k int, x []uint64) {
	switch k % 8 {
	case 0, 1: // product of two values below 2p, what the callers pass
		a, b := new(big.Int), new(big.Int)
		p2 := new(big.Int).Lsh(prime, 1)
		for _, v := range []*big.Int{a, b} {
			w := make([]uint64, words)
			for i := range w {
				w[i] = rng.Uint64()
			}
			v.Mod(toInt(w), p2)
			if k%16 == 1 {
				v.Sub(p2, big.NewInt(int64(1+rng.Uint64()%3)))
			}
		}
		toWords(a.Mul(a, b), x[:2*words])
	case 2: // any 2*words limbs
		for i := range x[:2*words] {
			x[i] = rng.Uint64()
		}
	case 3:
		check.FillEdge(rng, x[:2*words])
	case 4: // all ones: every carry ripples
		for i := range x[:2*words] {
			x[i] = ^uint64(0) - rng.Uint64()%2*uint64(i%3)
		}
	case 5: // below p*R
		w := make([]uint64, 2*words)
		for i := range w {
			w[i] = rng.Uint64()
		}
		toWords(new(big.Int).Mod(toInt(w), new(big.Int).Mul(prime, rmod)), x[:2*words])
	case 6: // sparse words
		for i := range x[:2*words] {
			x[i] = 0
			if rng.Uint64()%3 == 0 {
				x[i] = rng.Uint64()
			}
		}
	case 7: // multiples of p and neighbours
		v := new(big.Int).Mul(prime, new(big.Int).SetUint64(rng.Uint64()))
		v.Lsh(v, uint(rng.Uint64()%200))
		v.Add(v, big.NewInt(int64(rng.Uint64()%3)-1))
		v.Mod(v, new(big.Int).Mul(rmod, rmod))
		toWords(v, x[:2*words])
	}
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for k := 0; k < 640; k++ {
			x, z := check.New[FpX2](k), check.New[Fp](k/2)
			for i := range x {
				x[i] = rng.Uint64() // words above 2*words are not read
			}
			input(rng, k, x[:])
			want := ref(x[:])
			c := rec.Case(im.Name, fmt.Sprint("k", k%32), x)
			im.Fn(z, x)
			if d := check.Diff(z[:words], want); d != "" {
				t.Fatalf("%s k=%d x=%x: %s", im.Name, k, x[:2*words], d)
			}
			c.Out(z)
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	rng := check.NewRand(3)
	var x FpX2
	input(rng, 0, x[:])
	var z Fp
	check.Bench(b, impls, "indep", 8*words, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(&z, &x)
		}
	})
	// chained: the result is the low half of the next input
	var w [2]FpX2
	w[0], w[1] = x, x
	check.Bench(b, impls, "chain", 8*words, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn((*Fp)(w[i&1][:12]), &w[^i&1])
		}
	})
}
