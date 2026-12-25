package big

import (
	"fmt"
	"math/bits"
	"testing"

	upstream "plan9asm/amd64_arm64_opt/addMulVVW/linux_cloudflare_go/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(z, x []Word, y Word) (c Word)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialAddMulVVW)},
	{Name: "opt", Fn: addMulVVW},
}

func ref(z, x []Word, y Word) Word {
	c := uint(0)
	for i := range z {
		hi, lo := bits.Mul(uint(x[i]), uint(y))
		lo, cc := bits.Add(lo, c, 0)
		hi += cc
		lo, cc = bits.Add(lo, uint(z[i]), 0)
		hi += cc
		z[i], c = Word(lo), hi
	}
	return Word(c)
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for _, n := range check.Lens(50, 63, 64, 65, 96, 100, 127, 128, 129) {
			for k := 0; k < 12; k++ {
				z, x := check.Place[Word](k, n), check.Place[Word](k/2, n)
				check.Fill(rng, z)
				check.Fill(rng, x)
				m, a := Word(rng.Uint64()), Word(rng.Uint64())
				switch k % 6 {
				case 1, 2:
					check.FillEdge(rng, z)
					check.FillEdge(rng, x)
				case 3, 4: // every carry ripples through
					for i := range z {
						z[i], x[i] = ^Word(0), ^Word(0)
					}
					m, a = ^Word(0), ^Word(0)
					if k%6 == 4 {
						m, a = Word(rng.Uint64N(3)), Word(rng.Uint64N(3))
					}
				}
				_ = a
				want := append([]Word(nil), z...)
				wc := ref(want, x, m)
				c := rec.Case(im.Name, fmt.Sprint("n", n), x, z, m)
				got := im.Fn(z, x, m)
				if d := check.Diff(z, want); d != "" || got != wc {
					t.Fatalf("%s n=%d k=%d: %s carry %x want %x", im.Name, n, k, d, got, wc)
				}
				c.Out(z, got)
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	rng := check.NewRand(3)
	for _, n := range []int{4, 8, 12, 16, 32, 64} {
		z, x := make([]Word, n), make([]Word, n)
		check.Fill(rng, x)
		check.Bench(b, impls, fmt.Sprint("n=", n), n*8, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(z, x, 0x9e3779b97f4a7c15)
			}
		})
	}
	// Schoolbook multiplication as in basicMul: every call starts one word higher than the one before.
	for _, n := range []int{8, 32} {
		x, t := make([]Word, n), make([]Word, 2*n)
		check.Fill(rng, x)
		check.Bench(b, impls, fmt.Sprint("rows n=", n), n*8, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				j := i % n
				t[n+j] = fn(t[j:j+n], x, x[j])
			}
		})
	}
}
