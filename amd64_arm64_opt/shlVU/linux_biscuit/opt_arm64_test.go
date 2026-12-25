package big

import (
	"fmt"
	"testing"

	"plan9asm/amd64_arm64_opt/internal/check"
	upstream "plan9asm/amd64_arm64_opt/shlVU/linux_biscuit/upstream"
)

type optFn = func(z, x []Word, s uint) (c Word)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialShlVU)},
	{Name: "opt", Fn: shlVU},
}

func ref(z, x []Word, s uint) (c Word) {
	for i := range z {
		z[i] = x[i]<<s | c
		c = x[i] >> (64 - s)
	}
	return
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for _, n := range check.Lens(50, 63, 64, 65, 96, 100, 127, 128, 129) {
			for k := 0; k < 14; k++ {
				s := uint(rng.Uint64N(64))
				if k%7 == 2 {
					s = 0
				}
				z, x := check.Place[Word](k, n), check.Place[Word](k/2, n)
				check.Fill(rng, z)
				check.Fill(rng, x)
				if k%7 == 3 {
					check.FillEdge(rng, x)
				}
				if k >= 7 { // Lsh and Rsh of math/big work in place, also with a distance of some words
					d := k - 7
					if k == 13 {
						d = rng.IntN(n + 1)
					}
					buf := check.Place[Word](k, n+d)
					check.Fill(rng, buf)
					z, x = buf[d:], buf[:n]
				}
				want := make([]Word, n)
				wc := ref(want, x, s)
				group := fmt.Sprint("n", n)
				if k > 7 { // the official code goes upwards and overwrites words of x that it still needs
					if im.Name == "official" {
						continue
					}
					if im.Fn(z, x, s) != wc || check.Diff(z, want) != "" {
						t.Fatalf("%s n=%d k=%d s=%d: wrong", im.Name, n, k, s)
					}
					continue
				}
				c := rec.Case(im.Name, group, x, z, s)
				got := im.Fn(z, x, s)
				if d := check.Diff(z, want); d != "" || got != wc {
					t.Fatalf("%s n=%d k=%d s=%d: %s carry %x want %x", im.Name, n, k, s, d, got, wc)
				}
				c.Out(z, got)
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	rng := check.NewRand(3)
	for _, n := range []int{4, 8, 16, 32, 64} {
		z, x := make([]Word, n), make([]Word, n)
		check.Fill(rng, x)
		check.Bench(b, impls, fmt.Sprint("n=", n), n*8, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(z, x, 9)
			}
		})
	}
	n := 32
	z := make([]Word, n)
	check.Fill(rng, z)
	check.Bench(b, impls, fmt.Sprint("in place n=", n), n*8, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(z, z, 1)
		}
	})
	x := make([]Word, n)
	check.Bench(b, impls, fmt.Sprint("s=0 n=", n), n*8, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(z, x, 0)
		}
	})
}
