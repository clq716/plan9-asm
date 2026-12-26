//go:build arm64 || plan9_record

package mldsa

import (
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(dst *byte, f *fieldElement)

const portBits = 6

type portPacked = [32 * portBits]byte

// refPack places bit b of value i at bit portBits*i+b of the output.
func refPack(dst *portPacked, f *[256]fieldElement) {
	*dst = portPacked{}
	for i, v := range f {
		for b := 0; b < portBits; b++ {
			p := portBits*i + b
			dst[p/8] |= byte(v>>b&1) << (p % 8)
		}
	}
}

func refFast(dst *portPacked, f *[256]fieldElement) {
	for i := 0; i < 64; i++ {
		s, d := (*[4]fieldElement)(f[4*i:]), (*[3]byte)(dst[3*i:])
		x := s[0] | s[1]<<6 | s[2]<<12 | s[3]<<18
		d[0], d[1], d[2] = byte(x), byte(x>>8), byte(x>>16)
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		place := 0
		run := func(group string, gen func(i int) fieldElement) {
			t.Helper()
			f, dst := golden.New[[256]fieldElement](place), golden.New[portPacked](place/2)
			place++
			for i := range f {
				f[i] = gen(i)
			}
			var want, fast portPacked
			refPack(&want, f)
			if refFast(&fast, f); fast != want {
				t.Fatal("the benchmark reference is wrong")
			}
			c := rec.Case(im.Name, group, f[:])
			im.Fn(&dst[0], &f[0])
			if d := golden.Diff(dst[:], want[:]); d != "" {
				t.Fatalf("%s %s: %s", im.Name, group, d)
			}
			c.Out(dst[:])
		}
		for v := fieldElement(0); v < 1<<portBits; v++ {
			run("constant", func(int) fieldElement { return v })
		}
		for k := 0; k < 256; k++ { // a single value, and a single gap, at every position
			run("single", func(i int) fieldElement {
				if i == k {
					return 1<<portBits - 1
				}
				return 0
			})
			run("single", func(i int) fieldElement {
				if i == k {
					return 0
				}
				return 1<<portBits - 1
			})
		}
		for k := 0; k < 64; k++ {
			run("random", func(int) fieldElement { return fieldElement(rng.Uint32() % (1 << portBits)) })
		}
	})
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	f, dst := new([256]fieldElement), new(portPacked)
	for i := range f {
		f[i] = fieldElement(rng.Uint32() % (1 << portBits))
	}
	golden.Bench(b, impls, "n=256", 1024, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&dst[0], &f[0])
		}
	})
	golden.Ref(b, "go", "n=256", 1024, func(N int) {
		for i := 0; i < N; i++ {
			refFast(dst, f)
		}
	})
}
