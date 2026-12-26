//go:build arm64 || plan9_record

// Origin: refXor from golang/crypto, argon2/blamka_generic.go (BSD-3-Clause).

package argon2

import (
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(out, a, b, c *block)

// refXor is the loop of blamka_generic.go in golang.org/x/crypto/argon2.
func refXor(out, a, b, c *block) {
	for i := range out {
		out[i] ^= a[i] ^ b[i] ^ c[i]
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		run := func(group string, out, a, b, c *block) {
			t.Helper()
			want := *out
			// A copy of every input, because out may be one of them.
			x, y, z := *a, *b, *c
			refXor(&want, &x, &y, &z)
			r := rec.Case(im.Name, group, out, a, b, c)
			im.Fn(out, a, b, c)
			if d := golden.Diff(out[:], want[:]); d != "" {
				t.Fatalf("%s %s: %s", im.Name, group, d)
			}
			r.Out(out)
		}
		// Every block touches an inaccessible page at its end or start.
		newBlock := func(k int, special bool) *block {
			p := golden.New[block](k)
			if special {
				golden.FillEdge(rng, p[:])
			} else {
				golden.Fill(rng, p[:])
			}
			return p
		}
		for k := 0; k < 16; k++ {
			run("separate", newBlock(k, false), newBlock(k>>1, false), newBlock(k>>2, false), newBlock(k>>3, false))
		}
		run("edge", newBlock(0, true), newBlock(0, true), newBlock(1, true), newBlock(1, true))
		// One word set at a time: nothing else may change.
		for i := 0; i < 128; i += 5 {
			p := [4]*block{newBlock(0, false), newBlock(1, false), newBlock(0, false), newBlock(1, false)}
			for j := 1; j < 4; j++ {
				clear(p[j][:])
			}
			p[1+i%3][i] = 1 << (i % 64)
			run("oneword", p[0], p[1], p[2], p[3])
		}
		// out is one, two or all of the inputs.
		for k := 0; k < 2; k++ {
			x, a, b, c := newBlock(k, false), newBlock(k, false), newBlock(k, false), newBlock(k, false)
			run("out=a", x, x, b, c)
			run("out=b", x, a, x, c)
			run("out=c", x, a, b, x)
			run("out=a=b", x, x, x, c)
			run("out=a=b=c", x, x, x, x)
			run("a=b", x, a, a, c)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	p := new([4]block)
	for i := range p {
		golden.Fill(golden.NewRand(uint64(i)), p[i][:])
	}
	for _, v := range []struct {
		label string
		out   *block
	}{{"separate", &p[0]}, {"out=c", &p[3]}} {
		golden.Bench(b, impls, v.label, 1024, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(v.out, &p[1], &p[2], &p[3])
			}
		})
		golden.Ref(b, "go", v.label, 1024, func(N int) {
			for i := 0; i < N; i++ {
				refXor(v.out, &p[1], &p[2], &p[3])
			}
		})
	}
}
