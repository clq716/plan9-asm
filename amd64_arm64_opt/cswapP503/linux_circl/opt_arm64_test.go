package p503

import (
	"fmt"
	"math/big"
	"math/rand/v2"
	"testing"

	upstream "plan9asm/amd64_arm64_opt/cswapP503/linux_circl/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(x, y *Fp, choice uint8)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialCswapP503)},
	{Name: "opt", Fn: cswapP503},
}

const words = 8

var (
	prime = new(big.Int).Sub(new(big.Int).Mul(new(big.Int).Lsh(big.NewInt(1), 250), new(big.Int).Exp(big.NewInt(3), big.NewInt(159), nil)), big.NewInt(1))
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

// ref follows the official assembly: any nonzero choice selects.
func ref(x, y []uint64, choice uint8) (rx, ry []uint64) {
	if choice != 0 {
		return y, x
	}
	return x, y
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	choices := []uint8{0, 1, 0, 1, 2, 0x80, 0xff, 1}
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for k := 0; k < 640; k++ {
			x, y := check.New[Fp](k), check.New[Fp](k>>1)
			check.Fill(rng, x[:])
			check.Fill(rng, y[:]) // words above words are not read
			xv, yv := below(rng, twoP, words), anyWords(rng, k/8, words)
			if k%3 == 0 {
				xv, yv = special(rng), special(rng)
			}
			copy(x[:], xv)
			copy(y[:], yv)
			choice := choices[k%8]
			if k%16 == 15 {
				choice = uint8(rng.Uint32())
			}
			c := rec.Case(im.Name, fmt.Sprint("c", k%8, "a", k/8%2), x, y, choice)
			if k/8%2 == 1 { // the same element twice
				want := append([]uint64(nil), x[:words]...)
				im.Fn(x, x, choice)
				if d := check.Diff(x[:words], want); d != "" {
					t.Fatalf("%s k=%d x=y=%x choice=%d: %s", im.Name, k, xv, choice, d)
				}
				c.Out(x)
				continue
			}
			wx, wy := ref(xv, yv, choice)
			im.Fn(x, y, choice)
			if d := check.Diff(x[:words], wx) + check.Diff(y[:words], wy); d != "" {
				t.Fatalf("%s k=%d x=%x y=%x choice=%d: %s", im.Name, k, xv, yv, choice, d)
			}
			c.Out(x, y)
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	rng := check.NewRand(3)
	var x, y [8]Fp
	for i := range x {
		copy(x[i][:], below(rng, twoP, words))
		copy(y[i][:], below(rng, twoP, words))
	}
	check.Bench(b, impls, "indep", 8*words, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x[i&7], &y[i&7], uint8(i>>3&1))
		}
	})
	// chained: the same pair, through memory
	check.Bench(b, impls, "chain", 8*words, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x[0], &y[0], uint8(i&1))
		}
	})
}
