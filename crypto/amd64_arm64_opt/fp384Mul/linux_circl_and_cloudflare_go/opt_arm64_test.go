package p384

import (
	"encoding/binary"
	"fmt"
	"math/big"
	"testing"

	upstream "plan9asm/amd64_arm64_opt/fp384Mul/linux_circl_and_cloudflare_go/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(c, a, b *fp384)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialFp384Mul)},
	{Name: "opt", Fn: fp384Mul},
}

func toInt(x *fp384) *big.Int {
	var be [48]byte
	for i := range be {
		be[i] = x[47-i]
	}
	return new(big.Int).SetBytes(be[:])
}

// ref is the official definition: V = (a*b + m*p) / 2^384 with m = -a*b/p mod 2^384, minus p if V >= p.
func ref(a, b *fp384) (c fp384) {
	P, R := toInt(&p), new(big.Int).Lsh(big.NewInt(1), 384)
	T := new(big.Int).Mul(toInt(a), toInt(b))
	m := new(big.Int).Mul(new(big.Int).Mod(T, R), toInt(&pp))
	m.Mod(m, R)
	V := m.Mul(m, P).Add(m, T).Rsh(m, 384)
	if V.Cmp(P) >= 0 {
		V.Sub(V, P)
	}
	V.FillBytes(c[:])
	for i := 0; i < 24; i++ {
		c[i], c[47-i] = c[47-i], c[i]
	}
	return
}

func edge(k int) (x fp384) {
	limbs := []uint64{0, 1, 2, 0xffffffff, 0x100000000, 0xffffffff00000000, 0xfffffffffffffffe, ^uint64(0), 1 << 63, 0x100000001}
	for i := 0; i < 6; i++ {
		binary.LittleEndian.PutUint64(x[8*i:], limbs[(k*7+i*3+k/5)%len(limbs)])
	}
	return
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	P := p
	var pm1, R1, Rp fp384
	toR := func(v *big.Int) (x fp384) {
		v.FillBytes(x[:])
		for i := 0; i < 24; i++ {
			x[i], x[47-i] = x[47-i], x[i]
		}
		return
	}
	pm1 = toR(new(big.Int).Sub(toInt(&P), big.NewInt(1)))
	R1 = toR(new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 384), big.NewInt(1)))
	Rp = toR(new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 384), toInt(&P)))
	special := []fp384{{}, {1}, P, pm1, R1, Rp}
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for k := 0; k < 600; k++ {
			buf := check.Place[fp384](k, 3)
			a, b, c := &buf[0], &buf[1], &buf[2]
			switch {
			case k < 36:
				*a, *b = special[k/6], special[k%6]
			case k%3 == 0:
				*a, *b = edge(k), edge(k/3+1)
			default:
				check.Fill(rng, a[:])
				check.Fill(rng, b[:])
				if k%7 == 0 {
					*b = special[k%6]
				}
			}
			*c = edge(k + 3)
			dst, y := c, b
			switch k % 5 { // callers square (a == b) and multiply in place (c == a or c == b)
			case 1:
				dst = a
			case 2:
				dst = b
			case 3:
				y = a
			case 4:
				dst, y = a, a
			}
			want := ref(a, y)
			cs := rec.Case(im.Name, fmt.Sprint("k", k%20), buf)
			im.Fn(dst, a, y)
			if *dst != want {
				t.Fatalf("%s case %d: got %x want %x", im.Name, k, *dst, want)
			}
			cs.Out(buf)
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	x, y := edge(3), edge(8)
	check.Bench(b, impls, "chained", 0, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x, &x, &y)
		}
	})
	check.Bench(b, impls, "square", 0, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x, &x, &x)
		}
	})
}
