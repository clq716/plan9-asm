package p751

import (
	"fmt"
	"math/big"
	"math/bits"
	"math/rand/v2"
	"testing"

	"plan9asm/amd64_arm64_opt/internal/check"
	upstream "plan9asm/amd64_arm64_opt/sulP751/linux_circl/upstream"
)

type optFn = func(z, x, y *FpX2)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialSulP751)},
	{Name: "opt", Fn: sulP751},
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

// ref is the generic code of circl, modulo 2^(128*words) like the assembly.
func ref(x, y []uint64) []uint64 {
	z := make([]uint64, 2*words)
	var c uint64
	for i := range z {
		z[i], c = bits.Sub64(x[i], y[i], c)
	}
	if c != 0 { // add p to the upper half
		var d uint64
		for i := 0; i < words; i++ {
			z[words+i], d = bits.Add64(z[words+i], pw[i], d)
		}
	}
	return z
}

// pair returns test values number k.
func pair(rng *rand.Rand, k int) (x, y []uint64) {
	pR := new(big.Int).Lsh(prime, 64*words)
	switch k % 8 {
	case 0, 1: // below p*2^(64*words), what the callers pass
		return below(rng, pR, 2*words), below(rng, pR, 2*words)
	case 2: // products of values below 2p
		a := toInt(below(rng, twoP, words))
		b := toInt(below(rng, twoP, words))
		c := toInt(below(rng, twoP, words))
		return wordsOf(a.Mul(a, b), 2*words), wordsOf(c.Mul(c, b), 2*words)
	case 3: // equal, or one apart
		x = below(rng, pR, 2*words)
		v := new(big.Int).Add(toInt(x), big.NewInt(rng.Int64N(3)-1))
		v.Mod(v, new(big.Int).Lsh(big.NewInt(1), 128*words))
		return x, wordsOf(v, 2*words)
	case 4: // upper halves equal
		x, y = below(rng, pR, 2*words), below(rng, pR, 2*words)
		copy(y[words:], x[words:])
		return x, y
	default: // any words
		return anyWords(rng, k/8, 2*words), anyWords(rng, k/8+1, 2*words)
	}
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for k := 0; k < 640; k++ {
			x, y, z := check.New[FpX2](k), check.New[FpX2](k>>1), check.New[FpX2](k>>2)
			check.Fill(rng, x[:])
			check.Fill(rng, y[:]) // words above 2*words are not read
			xv, yv := pair(rng, k)
			copy(x[:], xv)
			copy(y[:], yv)
			alias := k / 8 % 4
			if alias == 3 {
				yv = xv
			}
			want := ref(xv, yv)
			c := rec.Case(im.Name, fmt.Sprint("v", k%8, "a", alias), x, y)
			out := z
			switch alias {
			case 0:
				im.Fn(z, x, y)
			case 1: // z == x
				im.Fn(x, x, y)
				out = x
			case 2: // z == y
				im.Fn(y, x, y)
				out = y
			case 3: // x == y
				im.Fn(z, x, x)
			}
			if d := check.Diff(out[:2*words], want); d != "" {
				t.Fatalf("%s k=%d x=%x y=%x: %s", im.Name, k, xv, yv, d)
			}
			c.Out(out)
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	rng := check.NewRand(3)
	var x, y, z FpX2
	pR := new(big.Int).Lsh(prime, 64*words)
	copy(x[:], below(rng, pR, 2*words))
	copy(y[:], below(rng, pR, 2*words))
	check.Bench(b, impls, "indep", 16*words, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(&z, &x, &y)
		}
	})
	// chained: each result is the next x
	check.Bench(b, impls, "chain", 16*words, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x, &x, &y)
		}
	})
}
