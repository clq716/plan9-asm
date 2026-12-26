package elliptic

import (
	"math/big"
	"math/rand/v2"
	"testing"

	"plan9asm/amd64_arm64_opt/internal/check"
	upstream "plan9asm/amd64_arm64_opt/p256OrdMul/linux_ehoney_elliptic/upstream"
)

type elem = [4]uint64

type optFn = func(res, in1, in2 []uint64)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialP256OrdMul)},
	{Name: "opt", Fn: p256OrdMul},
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
		for k := range 1500 {
			a, b, c := check.New[elem](k), check.New[elem](k+1), check.New[elem](k/2)
			ka, kb := rng.IntN(4), rng.IntN(4)
			*a, *b = value(rng, ka), value(rng, kb)
			switch k % 8 {
			case 0:
				c = a
			case 1:
				c = b
			case 2:
				b = a
			case 3:
				b, c = a, a
			}
			x, y := *a, *b
			want := ref(&x, &y)
			if ka == 3 || kb == 3 {
				if im.Name != "official" {
					if im.Fn(c[:], a[:], b[:]); *c != want {
						t.Fatalf("%s k=%d: %x * %x = %x, want %x", im.Name, k, x, y, *c, want)
					}
				}
				continue
			}
			cs := rec.Case(im.Name, "all", x, y)
			im.Fn(c[:], a[:], b[:])
			if *c != want {
				t.Fatalf("%s k=%d: %x * %x = %x, want %x", im.Name, k, x, y, *c, want)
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
	x, y := value(rng, 0), value(rng, 0)
	var z elem
	check.Bench(b, impls, "independent", 0, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(z[:], x[:], y[:])
		}
	})
	check.Bench(b, impls, "chained", 0, func(fn optFn, N int) {
		u := x
		for i := 0; i < N; i++ {
			fn(u[:], u[:], y[:])
		}
	})
}
