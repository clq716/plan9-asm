//go:build arm64 || plan9_record

package casetransform

import (
	"bytes"
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(dst, src []byte)

func refToLowerASCII(dst, src []byte) {
	for i, c := range src {
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		dst[i] = c
	}
}

func portFill(x []byte, k int, rnd func() uint32) {
	for i := range x {
		switch k % 4 {
		case 0: // letters and their neighbours
			x[i] = "@AZ[`az{MNno\xc1\xda\x00 "[rnd()&15]
		case 1: // capital letters only
			x[i] = 'A' + byte(rnd()%26)
		default:
			x[i] = byte(rnd())
		}
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(300, 383, 384, 385, 511, 512, 513, 1000, 4097) {
			for k := 0; k < 6; k++ {
				d, s := golden.Place[byte](k, n), golden.Place[byte](k/2, n)
				portFill(s, k, rng.Uint32)
				want := make([]byte, n)
				refToLowerASCII(want, s)
				c := rec.Case(im.Name, fmt.Sprint("n", n), s)
				im.Fn(d, s)
				if e := golden.Diff(d, want); e != "" {
					t.Fatalf("%s n=%d k=%d: %s", im.Name, n, k, e)
				}
				c.Out(d)
			}
			// in place
			x := golden.Place[byte](n, n)
			portFill(x, n/2, rng.Uint32)
			want := make([]byte, n)
			refToLowerASCII(want, x)
			c := rec.Case(im.Name, fmt.Sprint("n", n), x)
			im.Fn(x, x)
			if e := golden.Diff(x, want); e != "" {
				t.Fatalf("%s n=%d in place: %s", im.Name, n, e)
			}
			c.Out(x)
		}
	})
}

// TestPortValue puts all byte values at all positions of a vector.
func TestPortValue(t *testing.T) {
	rec := golden.Open(t, "value")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for _, n := range []int{5, 13, 29, 61, 256, 511} {
			for v := 0; v < 256; v++ {
				s, d := golden.Place[byte](v, n), golden.Place[byte](v+1, n)
				for i := range s {
					s[i] = byte(v + i*37)
				}
				want := make([]byte, n)
				refToLowerASCII(want, s)
				c := rec.Case(im.Name, fmt.Sprint("n", n), s)
				im.Fn(d, s)
				if e := golden.Diff(d, want); e != "" {
					t.Fatalf("%s n=%d v=%d: %s", im.Name, n, v, e)
				}
				c.Out(d)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{8, 24, 100, 1024, 65536} {
		src, dst := bytes.Repeat([]byte("MiXeD:Case!"), n/11+1)[:n], make([]byte, n)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(dst, src)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				refToLowerASCII(dst, src)
			}
		})
	}
}
