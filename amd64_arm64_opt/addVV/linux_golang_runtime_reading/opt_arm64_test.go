package big

import (
	"fmt"
	"math/bits"
	"testing"

	upstream "plan9asm/amd64_arm64_opt/addVV/linux_golang_runtime_reading/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(z, x, y []Word) (c Word)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialAddVV)},
	{Name: "opt", Fn: addVV},
}

func ref(z, x, y []Word) Word {
	var c uint
	for i := range z {
		var s uint
		s, c = bits.Add(uint(x[i]), uint(y[i]), c)
		z[i] = Word(s)
	}
	return Word(c)
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for _, n := range check.Lens(50, 63, 64, 65, 95, 96, 100, 127, 128, 129, 200) {
			for k := 0; k < 15; k++ {
				z, x, y := check.Place[Word](k, n), check.Place[Word](k/2, n), check.Place[Word](k/4, n)
				check.Fill(rng, z)
				check.Fill(rng, x)
				check.Fill(rng, y)
				switch k % 5 {
				case 1:
					check.FillEdge(rng, x)
					check.FillEdge(rng, y)
				case 2, 3, 4: // a carry starts at one word and runs up to another one, or to the end
					lo, hi := 0, n
					if n > 0 && k%5 > 2 {
						lo = rng.IntN(n)
						hi = lo + 1 + rng.IntN(n-lo)
					}
					for i := lo; i < hi; i++ {
						y[i] = ^x[i]
						if i == lo && k != 2 {
							x[i], y[i] = ^Word(0), 1+y[i]>>1
						}
					}
				}
				switch k / 5 { // callers add in place
				case 1:
					copy(z, x)
					x = z
				case 2:
					copy(z, y)
					y = z
				}
				want := make([]Word, n)
				wc := ref(want, x, y)
				c := rec.Case(im.Name, fmt.Sprint("n", n), x, y, z)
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
	for _, n := range []int{4, 8, 16, 32, 64} {
		z, x, y := make([]Word, n), make([]Word, n), make([]Word, n)
		check.Fill(rng, x)
		check.Fill(rng, y)
		check.Bench(b, impls, fmt.Sprint("n=", n), n*8, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(z, x, y)
			}
		})
	}
}
