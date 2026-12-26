package p751

import (
	"fmt"
	"math/big"
	"math/rand/v2"
	"testing"

	"plan9asm/amd64_arm64_opt/internal/check"
	upstream "plan9asm/amd64_arm64_opt/mulP751/linux_circl/upstream"
)

type optFn = func(z *FpX2, x, y *Fp)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialMulP751)},
	{Name: "opt", Fn: mulP751},
}

const words = 12

var prime = new(big.Int).Sub(new(big.Int).Mul(new(big.Int).Lsh(big.NewInt(1), 372), new(big.Int).Exp(big.NewInt(3), big.NewInt(239), nil)), big.NewInt(1))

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

// input fills the words of a factor; kind selects the distribution.
func input(rng *rand.Rand, kind int, x []uint64) {
	switch kind % 8 {
	case 0, 1: // below 2p, what the callers pass
		for i := range x {
			x[i] = rng.Uint64()
		}
		toWords(new(big.Int).Mod(toInt(x), new(big.Int).Lsh(prime, 1)), x)
	case 2: // any words
		for i := range x {
			x[i] = rng.Uint64()
		}
	case 3:
		check.FillEdge(rng, x)
	case 4: // all ones
		for i := range x {
			x[i] = ^uint64(0)
		}
	case 5: // 2p - 1 and neighbours
		toWords(new(big.Int).Sub(new(big.Int).Lsh(prime, 1), big.NewInt(int64(1+rng.Uint64()%3))), x)
	case 6: // the halves differ in one direction only: both signs of xl - xh
		for i := range x {
			x[i] = rng.Uint64()
		}
		h := len(x) / 2
		copy(x[h:], x[:h])
		x[h+int(rng.Uint64()%uint64(h))] += uint64(int64(rng.Uint64()%3) - 1)
	case 7: // sparse
		for i := range x {
			x[i] = 0
			if rng.Uint64()%3 == 0 {
				x[i] = rng.Uint64()
			}
		}
	}
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for k := 0; k < 640; k++ {
			x, y, z := check.New[Fp](k), check.New[Fp](k/2), check.New[FpX2](k/4)
			for i := range x {
				x[i], y[i] = rng.Uint64(), rng.Uint64() // words above FpWords are not read
			}
			input(rng, k, x[:words])
			input(rng, k/8, y[:words])
			if k%11 == 5 {
				y = x
			}
			want := make([]uint64, 2*words)
			toWords(new(big.Int).Mul(toInt(x[:words]), toInt(y[:words])), want)
			c := rec.Case(im.Name, fmt.Sprint("k", k%32), x, y)
			im.Fn(z, x, y)
			if d := check.Diff(z[:2*words], want); d != "" {
				t.Fatalf("%s k=%d x=%x y=%x: %s", im.Name, k, x[:words], y[:words], d)
			}
			c.Out(z)
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	rng := check.NewRand(3)
	var x, y Fp
	input(rng, 0, x[:words])
	input(rng, 0, y[:words])
	var z FpX2
	check.Bench(b, impls, "indep", 8*words, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(&z, &x, &y)
		}
	})
	// chained: the low half of each product is a factor of the next one
	var w [2]FpX2
	copy(w[0][:], x[:])
	copy(w[1][:], x[:])
	check.Bench(b, impls, "chain", 8*words, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(&w[i&1], (*Fp)(w[^i&1][:12]), &y)
		}
	})
}
