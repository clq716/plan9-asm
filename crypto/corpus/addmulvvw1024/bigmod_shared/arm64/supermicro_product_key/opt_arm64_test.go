package bigmod

import (
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/crypto/corpus/addmulvvw1024/bigmod_shared/arm64/supermicro_product_key/upstream"
	"plan9asm/crypto/internal/check"
)

type optFn = func(z, x *uint, y uint) (c uint)

const words = 16

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](bigmod.OfficialAddMulVVW1024)},
	{Name: "opt", Fn: addMulVVW1024},
}

func ref(z, x []uint, y uint) (c uint) {
	for i := range z {
		hi, lo := bits.Mul(x[i], y)
		lo, cc := bits.Add(lo, z[i], 0)
		hi += cc
		z[i], cc = bits.Add(lo, c, 0)
		c = hi + cc
	}
	return
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for k := 0; k < 400; k++ {
			z, x := check.Place[uint](k, words), check.Place[uint](k/2, words)
			y := uint(rng.Uint64())
			switch k % 4 {
			case 0:
				check.Fill(rng, z)
				check.Fill(rng, x)
			case 1:
				check.FillEdge(rng, z)
				check.FillEdge(rng, x)
			case 2: // every carry ripples through
				for i := range z {
					z[i], x[i] = ^uint(0), ^uint(0)
				}
				y = ^uint(0) - uint(k/4%3)
			case 3:
				check.Fill(rng, z)
				copy(x, z)
				y = uint(rng.Uint64N(3))
			}
			want := append([]uint(nil), z...)
			wc := ref(want, x, y)
			c := rec.Case(im.Name, "all", z, x, y)
			got := im.Fn(&z[0], &x[0], y)
			if d := check.Diff(z, want); d != "" || got != wc {
				t.Fatalf("%s k=%d: %s carry %x want %x", im.Name, k, d, got, wc)
			}
			c.Out(z, got)
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	z, x := make([]uint, words), make([]uint, words)
	check.Fill(check.NewRand(3), x)
	check.Bench(b, impls, fmt.Sprint("words=", words), words*8, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(&z[0], &x[0], 0x9e3779b97f4a7c15)
		}
	})
	// Montgomery multiplication as in bigmod: two calls per operation, z moves up one word each time.
	m, t := make([]uint, words), make([]uint, 2*words)
	check.Fill(check.NewRand(4), m)
	check.Bench(b, impls, "montgomery row", 2*words*8, func(fn optFn, N int) {
		var c uint
		for i := 0; i < N; i++ {
			j := i % words
			c1 := fn(&t[j], &x[0], x[j])
			c2 := fn(&t[j], &m[0], t[j]*0x9e3779b97f4a7c15)
			t[words+j], c = bits.Add(c1, c2, c)
		}
	})
}
