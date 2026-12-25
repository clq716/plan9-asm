package bn256

import (
	"fmt"
	"math/big"
	"math/rand/v2"
	"testing"

	upstream "plan9asm/amd64_arm64_opt/gfpMul/linux_quorum_and_go_wallet_sdk_bn256/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(c, a, b *gfP)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialGfpMul)},
	{Name: "opt", Fn: gfpMul},
}

// keepTopCarry: the official code compares the full sum, carry word included,
// with p before it subtracts p (false: only the low 256 bits are compared).
const keepTopCarry = false

// unreducedOK: the official code also gives ref's result for inputs >= p. The
// gmsm code does not (its two accumulators drop a carry, e.g. for
// a = b = 2^256-1); such inputs are not valid gfP values, so for them only opt
// is checked against ref.
const unreducedOK = true

func toBig(x *gfP) *big.Int {
	b := make([]byte, 32)
	for i := 0; i < 4; i++ {
		for j := 0; j < 8; j++ {
			b[31-8*i-j] = byte(x[i] >> (8 * j))
		}
	}
	return new(big.Int).SetBytes(b)
}

func fromBig(v *big.Int) (x gfP) {
	b := v.FillBytes(make([]byte, 32))
	for i := 0; i < 4; i++ {
		for j := 0; j < 8; j++ {
			x[i] |= uint64(b[31-8*i-j]) << (8 * j)
		}
	}
	return
}

var (
	bigP    = toBig((*gfP)(&p2))
	bigR    = new(big.Int).Lsh(big.NewInt(1), 256)
	bigPinv = new(big.Int).ModInverse(bigP, bigR) // p^-1 mod 2^256
)

// ref is Montgomery multiplication as the official code does it for any 256-bit
// inputs: S = (a*b + m*p) / 2^256 with m = -a*b/p mod 2^256, then one
// subtraction of p if S (or, without the top carry, S mod 2^256) is not below p.
func ref(a, b *gfP) gfP {
	t := new(big.Int).Mul(toBig(a), toBig(b))
	m := new(big.Int).Mul(t, bigPinv)
	m.Neg(m).Mod(m, bigR)
	s := m.Mul(m, bigP).Add(m, t).Rsh(m, 256)
	if !keepTopCarry {
		s.Mod(s, bigR)
	}
	if s.Cmp(bigP) >= 0 {
		s.Sub(s, bigP)
	}
	return fromBig(s.Mod(s, bigR))
}

// value returns one input of the given kind: reduced values below p, special
// values, or unreduced 256-bit values.
func value(rng *rand.Rand, kind int) (x gfP) {
	pm1 := new(big.Int).Sub(bigP, big.NewInt(1))
	switch kind {
	case 0: // random below p
		for i := range x {
			x[i] = rng.Uint64()
		}
		return fromBig(toBig(&x).Mod(toBig(&x), bigP))
	case 1: // edges below p
		switch rng.IntN(8) {
		case 0:
			return gfP{}
		case 1:
			return gfP{1}
		case 2:
			return fromBig(pm1)
		case 3:
			return fromBig(new(big.Int).Sub(bigP, big.NewInt(int64(2+rng.IntN(1000)))))
		case 4:
			return fromBig(new(big.Int).Mod(bigR, bigP)) // Montgomery one
		case 5: // all ones below the top word of p
			x = gfP{^uint64(0), ^uint64(0), ^uint64(0), p2[3] - 1}
			return x
		case 6:
			x[rng.IntN(4)] = rng.Uint64() % p2[3]
			return x
		default:
			x = gfP{rng.Uint64(), rng.Uint64(), rng.Uint64(), rng.Uint64() >> (1 + rng.IntN(63))}
			return fromBig(toBig(&x).Mod(toBig(&x), bigP))
		}
	default: // unreduced 256-bit values
		switch rng.IntN(5) {
		case 0:
			return gfP{^uint64(0), ^uint64(0), ^uint64(0), ^uint64(0)}
		case 1:
			return gfP(p2)
		case 2:
			return fromBig(new(big.Int).Add(bigP, big.NewInt(int64(rng.IntN(1000)))))
		default:
			for i := range x {
				x[i] = rng.Uint64()
			}
			x[3] |= p2[3]
			return x
		}
	}
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1)
		for k := 0; k < 1200; k++ {
			ka, kb := k%3, (k/3)%3
			if k >= 900 { // reduced inputs only, both orders of the kinds
				ka, kb = k%2, (k/2)%2
			}
			a, b := check.New[gfP](k), check.New[gfP](k+1)
			*a, *b = value(rng, ka), value(rng, kb)
			c := check.New[gfP](k / 2)
			want := ref(a, b)
			if (ka == 2 || kb == 2) && !unreducedOK {
				if im.Name != "official" {
					im.Fn(c, a, b)
					if *c != want {
						t.Fatalf("%s: %x * %x = %x, want %x", im.Name, *a, *b, *c, want)
					}
				}
				continue
			}
			group := fmt.Sprint("kinds", ka, kb)
			cs := rec.Case(im.Name, group, a, b)
			im.Fn(c, a, b)
			if *c != want {
				t.Fatalf("%s: %x * %x = %x, want %x", im.Name, *a, *b, *c, want)
			}
			cs.Out(c)
		}
		// aliasing as callers use it: c == a, c == b, a == b, all three
		for k := 0; k < 200; k++ {
			x, y := value(rng, k%2), value(rng, (k/2)%2)
			a, b := check.New[gfP](k), check.New[gfP](k+1)
			*a, *b = x, y
			var want gfP
			cs := rec.Case(im.Name, fmt.Sprint("alias", k%4), a, b)
			switch k % 4 {
			case 0:
				want = ref(&x, &y)
				im.Fn(a, a, b)
				if *a != want {
					t.Fatalf("%s: c==a %x", im.Name, *a)
				}
			case 1:
				want = ref(&x, &y)
				im.Fn(b, a, b)
				if *b != want {
					t.Fatalf("%s: c==b %x", im.Name, *b)
				}
			case 2:
				c := check.New[gfP](k / 2)
				want = ref(&x, &x)
				im.Fn(c, a, a)
				if *c != want {
					t.Fatalf("%s: a==b %x", im.Name, *c)
				}
				*b = *c
			default:
				want = ref(&x, &x)
				im.Fn(a, a, a)
				if *a != want {
					t.Fatalf("%s: c==a==b %x", im.Name, *a)
				}
			}
			cs.Out(a, b)
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	rng := check.NewRand(7)
	x, y := value(rng, 0), value(rng, 0)
	var z gfP
	check.Bench(b, impls, "independent", 32, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(&z, &x, &y)
		}
	})
	check.Bench(b, impls, "chained", 32, func(fn optFn, N int) {
		u := x
		for i := 0; i < N; i++ {
			fn(&u, &u, &y)
		}
	})
}
