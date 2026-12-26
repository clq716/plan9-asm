package p751

import (
	"fmt"
	"math/big"
	"math/bits"
	"math/rand/v2"
	"testing"

	"plan9asm/amd64_arm64_opt/internal/check"
	upstream "plan9asm/amd64_arm64_opt/modP751/linux_circl/upstream"
)

type optFn = func(x *Fp)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialModP751)},
	{Name: "opt", Fn: modP751},
}

const words = 12

var (
	prime = new(big.Int).Sub(new(big.Int).Mul(new(big.Int).Lsh(big.NewInt(1), 372), new(big.Int).Exp(big.NewInt(3), big.NewInt(239), nil)), big.NewInt(1))
	twoP  = new(big.Int).Lsh(prime, 1)
	pw    = wordsOf(prime, words)
	p2w   = wordsOf(twoP, words)
)

func toInt(w []uint64) *big.Int {
	v := new(big.Int)
	for i := len(w) - 1; i >= 0; i-- {
		v.Lsh(v, 64).Or(v, new(big.Int).SetUint64(w[i]))
	}
	return v
}

func wordsOf(v *big.Int, n int) []uint64 {
	w := make([]uint64, n)
	t := new(big.Int).Set(v)
	m := new(big.Int).SetUint64(^uint64(0))
	for i := range w {
		w[i] = new(big.Int).And(t, m).Uint64()
		t.Rsh(t, 64)
	}
	return w
}

// below returns a uniform value below m in n words.
func below(rng *rand.Rand, m *big.Int, n int) []uint64 {
	w := make([]uint64, n+1)
	for i := range w {
		w[i] = rng.Uint64()
	}
	return wordsOf(new(big.Int).Mod(toInt(w), m), n)
}

// special returns one of the values next to 0, p and 2p, or a random one below 2p.
func special(rng *rand.Rand) []uint64 {
	vals := []*big.Int{big.NewInt(0), big.NewInt(1), big.NewInt(2)}
	for _, m := range []*big.Int{prime, twoP} {
		for d := int64(-2); d <= 1; d++ {
			vals = append(vals, new(big.Int).Add(m, big.NewInt(d)))
		}
	}
	if i := rng.IntN(len(vals) + 3); i < len(vals) {
		return wordsOf(vals[i], words)
	}
	return below(rng, twoP, words)
}

// anyWords returns n words of kind k: random, edge values, carries that ripple, sparse.
func anyWords(rng *rand.Rand, k, n int) []uint64 {
	w := make([]uint64, n)
	switch k % 4 {
	case 0:
		check.Fill(rng, w)
	case 1:
		check.FillEdge(rng, w)
	case 2:
		for i := range w {
			w[i] = ^uint64(0)
			if rng.IntN(8) == 0 {
				w[i] = rng.Uint64()
			}
		}
	case 3:
		for i := range w {
			if rng.IntN(3) == 0 {
				w[i] = rng.Uint64() >> (rng.Uint64() % 64)
			}
		}
	}
	return w
}

// ref is the generic code of circl: x - p unless that borrows.
func ref(x []uint64) []uint64 {
	t := make([]uint64, words)
	var b uint64
	for i := range t {
		t[i], b = bits.Sub64(x[i], pw[i], b)
	}
	if b != 0 {
		return append([]uint64(nil), x[:words]...)
	}
	return t
}

func value(rng *rand.Rand, k int) []uint64 {
	switch k % 8 {
	case 0, 1, 2: // below 2p, what the callers pass
		return below(rng, twoP, words)
	case 3:
		return special(rng)
	case 4: // next to p
		return wordsOf(new(big.Int).Add(prime, big.NewInt(rng.Int64N(7)-3)), words)
	case 5: // below p: unchanged
		return below(rng, prime, words)
	default:
		return anyWords(rng, k/8, words)
	}
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for k := 0; k < 640; k++ {
			x := check.New[Fp](k)
			check.Fill(rng, x[:]) // words above words are not read
			xv := value(rng, k)
			copy(x[:], xv)
			want := ref(xv)
			c := rec.Case(im.Name, fmt.Sprint("v", k%32), x)
			im.Fn(x)
			if d := check.Diff(x[:words], want); d != "" {
				t.Fatalf("%s k=%d x=%x: %s", im.Name, k, xv, d)
			}
			c.Out(x)
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	rng := check.NewRand(3)
	var x [8]Fp
	for i := range x {
		copy(x[i][:], below(rng, twoP, words))
	}
	check.Bench(b, impls, "indep", 8*words, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x[i&7])
		}
	})
	// chained: the same value, through memory
	check.Bench(b, impls, "chain", 8*words, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x[0])
		}
	})
}
