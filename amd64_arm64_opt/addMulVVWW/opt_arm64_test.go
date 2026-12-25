package big

import (
	"fmt"
	"math/bits"
	"testing"

	upstream "plan9asm/amd64_arm64_opt/addMulVVWW/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(z, x, y []Word, m, a Word) (c Word)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialAddMulVVWW)},
	{Name: "opt", Fn: addMulVVWW},
}

func ref(z, x, y []Word, m, a Word) Word {
	c := uint(a)
	for i := range z {
		hi, lo := bits.Mul(uint(y[i]), uint(m))
		lo, cc := bits.Add(lo, c, 0)
		hi += cc
		lo, cc = bits.Add(lo, uint(x[i]), 0)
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
				z, x, y := check.Place[Word](k, n), check.Place[Word](k/2, n), check.Place[Word](k/4, n)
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
				check.Fill(rng, y)
				if k%6 != 0 {
					copy(y, z)
				}
				if k >= 6 { // callers add to z
					copy(z, x)
					x = z
				}
				want := append([]Word(nil), z...)
				wc := ref(want, x, y, m, a)
				c := rec.Case(im.Name, fmt.Sprint("n", n), x, y, z, m, a)
				got := im.Fn(z, x, y, m, a)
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
				fn(z, z, x, 0x9e3779b97f4a7c15, 0)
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
				t[n+j] = fn(t[j:j+n], t[j:j+n], x, x[j], 0)
			}
		})
	}
}
