package big

import (
	"fmt"
	"math/bits"
	"testing"

	upstream "plan9asm/amd64_arm64_opt/addVW/linux_golang_runtime_reading/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(z, x []Word, y Word) (c Word)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialAddVW)},
	{Name: "opt", Fn: addVW},
}

func ref(z, x []Word, y Word) Word {
	c := uint(y)
	for i := range z {
		var s uint
		s, c = bits.Add(uint(x[i]), c, 0)
		z[i] = Word(s)
	}
	return Word(c)
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for _, n := range check.Lens(50, 63, 64, 65, 96, 100, 127, 128, 129) {
			for k := 0; k < 16; k++ {
				z, x := check.Place[Word](k, n), check.Place[Word](k/2, n)
				check.Fill(rng, z)
				check.Fill(rng, x)
				y := Word(rng.Uint64())
				switch k % 8 {
				case 1:
					check.FillEdge(rng, x)
					y = Word(rng.Uint64N(3))
				case 2:
					y = 0
				case 3:
					y = ^Word(0)
				case 4, 5, 6, 7: // the carry runs through the first words, or through all
					hi := n
					if k%8 > 4 {
						hi = rng.IntN(n + 1)
					}
					for i := 0; i < hi; i++ {
						x[i] = ^Word(0)
					}
					y = 1
				}
				if k >= 8 { // callers also work in place
					copy(z, x)
					x = z
				}
				want := make([]Word, n)
				wc := ref(want, x, y)
				c := rec.Case(im.Name, fmt.Sprint("n", n), x, z, y)
				got := im.Fn(z, x, y)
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
	for _, n := range []int{2, 4, 8, 16, 32, 64} {
		z, x := make([]Word, n), make([]Word, n)
		check.Fill(rng, x)
		check.Bench(b, impls, fmt.Sprint("n=", n), n*8, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(z, x, Word(i&1)) // callers pass on the carry of addVV
			}
		})
	}
	for _, n := range []int{8, 32} {
		z := make([]Word, n)
		check.Fill(rng, z)
		check.Bench(b, impls, fmt.Sprint("in place n=", n), n*8, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(z, z, Word(i&1))
			}
		})
	}
}
