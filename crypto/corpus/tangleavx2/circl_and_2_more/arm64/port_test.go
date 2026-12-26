//go:build arm64 || plan9_record

package common

import (
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(p *[256]int16)

// refOp is the definition of the tangled order.
func refOp(p *[256]int16) {
	x := *p
	for g := 0; g < 256; g += 64 {
		for c := range 16 {
			for r := range 4 {
				p[g+16*r+c] = x[g+4*c+r]
			}
		}
	}
}

// refInverse undoes refOp.
func refInverse(p *[256]int16) {
	var at [256]int16
	for i := range at {
		at[i] = int16(i)
	}
	refOp(&at)
	x := *p
	for i, j := range at {
		p[j] = x[i]
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for k := range 24 {
			p := golden.Place[int16](k, 256)
			golden.Fill(rng, p)
			if k < 4 { // distinct values show every wrong position
				for i := range p {
					p[i] = int16(i*0x101 + k)
				}
			}
			in := [256]int16(p)
			want := in
			refOp(&want)
			c := rec.Case(im.Name, "random", p)
			im.Fn((*[256]int16)(p))
			if d := golden.Diff(p, want[:]); d != "" {
				t.Fatalf("%s k=%d: %s", im.Name, k, d)
			}
			c.Out(p)
			back := [256]int16(p)
			if refInverse(&back); back != in {
				t.Fatalf("%s k=%d: the inverse does not restore the input", im.Name, k)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	x := new([8][256]int16) // calls do not wait for the stores of the previous one
	for i := range x {
		golden.Fill(rng, x[i][:])
	}
	golden.Bench(b, impls, "n=256", 512, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x[i&7])
		}
	})
	golden.Ref(b, "go", "n=256", 512, func(N int) {
		for i := 0; i < N; i++ {
			refOp(&x[i&7])
		}
	})
}
