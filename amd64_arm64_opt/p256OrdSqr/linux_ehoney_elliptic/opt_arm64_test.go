package elliptic

import (
	"fmt"
	"math/big"
	"math/rand/v2"
	"testing"

	"plan9asm/amd64_arm64_opt/internal/check"
	upstream "plan9asm/amd64_arm64_opt/p256OrdSqr/linux_ehoney_elliptic/upstream"
)

type elem = [4]uint64

type optFn = func(res, in []uint64, n int)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialP256OrdSqr)},
	{Name: "opt", Fn: p256OrdSqr},
}

var ordN, _ = new(big.Int).SetString("ffffffff00000000ffffffffffffffffbce6faada7179e84f3b9cac2fc632551", 16)
var ordR = new(big.Int).Lsh(big.NewInt(1), 256)
var ordK = new(big.Int).Sub(ordR, new(big.Int).ModInverse(ordN, ordR)) // -1/n mod 2^256

func toBig(x *elem) *big.Int {
	b := make([]byte, 32)
	for i := range 32 {
		b[31-i] = byte(x[i/8] >> (i % 8 * 8))
	}
	return new(big.Int).SetBytes(b)
}

func fromBig(v *big.Int) (x elem) {
	b := v.FillBytes(make([]byte, 32))
	for i := range 32 {
		x[i/8] |= uint64(b[31-i]) << (i % 8 * 8)
	}
	return
}

// ref is a*b/2^256 for any 256-bit inputs: (a*b + m*n) / 2^256 with 0 <= m < 2^256,
// less n once if that is not negative. The official code loses a carry for some
// inputs that are not below n, which its callers never pass, so with these only
// the replacement is compared with ref.
func ref(a, b *elem) elem {
	t := new(big.Int).Mul(toBig(a), toBig(b))
	m := new(big.Int).Mul(t, ordK)
	m.Mod(m, ordR).Mul(m, ordN).Add(m, t).Rsh(m, 256)
	if m.Cmp(ordN) >= 0 {
		m.Sub(m, ordN)
	}
	return fromBig(m)
}

// value returns an input: below n (kinds 0 to 2) or any 256-bit value (kind 3).
func value(rng *rand.Rand, kind int) (x elem) {
	check.FillEdge(rng, x[:])
	switch kind {
	case 0, 1:
		return fromBig(new(big.Int).Mod(toBig(&x), ordN))
	case 2: // near 0 or near n
		d := big.NewInt(rng.Int64N(4))
		if rng.IntN(2) == 0 {
			return fromBig(d)
		}
		return fromBig(d.Sub(ordN, d.Add(d, big.NewInt(1))))
	}
	if rng.IntN(4) == 0 { // the largest values, and those around n
		x = elem{^uint64(0), ^uint64(0), ^uint64(0), ^uint64(0)}
		if rng.IntN(2) == 0 {
			x = fromBig(new(big.Int).Add(ordN, big.NewInt(rng.Int64N(3))))
		}
	}
	return
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for k := range 900 {
			a, c := check.New[elem](k), check.New[elem](k/2)
			ka := rng.IntN(4)
			*a = value(rng, ka)
			if k%4 == 0 {
				c = a
			}
			x, n := *a, 1+k%3
			if k%16 == 1 {
				n = 1 + rng.IntN(40)
			}
			want := x
			for range n {
				want = ref(&want, &want)
			}
			if ka == 3 {
				if im.Name != "official" {
					want = fromBig(new(big.Int).Mod(toBig(&want), ordN)) // always fully reduced
					if im.Fn(c[:], a[:], n); *c != want {
						t.Fatalf("%s k=%d: %x squared %d times = %x, want %x", im.Name, k, x, n, *c, want)
					}
				}
				continue
			}
			cs := rec.Case(im.Name, "all", x, n)
			im.Fn(c[:], a[:], n)
			if *c != want {
				t.Fatalf("%s k=%d: %x squared %d times = %x, want %x", im.Name, k, x, n, *c, want)
			}
			if c != a && *a != x {
				t.Fatalf("%s k=%d: the input was changed", im.Name, k)
			}
			cs.Out(c)
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	rng := check.NewRand(7)
	x := value(rng, 0)
	var z elem
	for _, n := range []int{1, 5, 32} { // the chains for inversion use 1 to 64
		check.Bench(b, impls, fmt.Sprint("n=", n), 0, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(z[:], x[:], n)
			}
		})
	}
	check.Bench(b, impls, "chained n=1", 0, func(fn optFn, N int) {
		u := x
		for i := 0; i < N; i++ {
			fn(u[:], u[:], 1)
		}
	})
}
