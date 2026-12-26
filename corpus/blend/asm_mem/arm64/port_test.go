//go:build arm64 || plan9_record

package mem

import (
	"encoding/binary"
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(dst []byte, src []byte) int

func refBlend(dst, src []byte) int {
	n := min(len(dst), len(src))
	for i := 0; i < n; i++ {
		dst[i] |= src[i]
	}
	return n
}

// refBlendWords is the reference with word loads, as a Go programmer would tune it.
func refBlendWords(dst, src []byte) int {
	n := min(len(dst), len(src))
	d, s := dst[:n], src[:n]
	for len(d) >= 8 && len(s) >= 8 {
		binary.LittleEndian.PutUint64(d, binary.LittleEndian.Uint64(d)|binary.LittleEndian.Uint64(s))
		d, s = d[8:], s[8:]
	}
	for i := range d {
		d[i] |= s[i]
	}
	return n
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(270, 511, 512, 513, 1000, 4096, 5001) {
			for k := 0; k < 4; k++ {
				// one of the slices may be longer than the other, the rest of dst must survive
				dn, sn := n, n
				if k == 2 {
					dn += 1 + rng.IntN(40)
				} else if k == 3 {
					sn += 1 + rng.IntN(40)
				}
				dst, src := golden.Place[byte](k, dn), golden.Place[byte](k/2+k, sn)
				golden.Fill(rng, dst)
				golden.Fill(rng, src)
				want := append([]byte(nil), dst...)
				refBlend(want, src)
				c := rec.Case(im.Name, fmt.Sprint("n", n), dst, src)
				got := im.Fn(dst, src)
				if got != n {
					t.Fatalf("%s n=%d k=%d: returned %d", im.Name, n, k, got)
				}
				if d := golden.Diff(dst, want); d != "" {
					t.Fatalf("%s n=%d k=%d: %s", im.Name, n, k, d)
				}
				c.Out(got, dst)
			}
			// dst and src are the same slice
			x := golden.Place[byte](n, n)
			golden.Fill(rng, x)
			want := append([]byte(nil), x...)
			c := rec.Case(im.Name, "same", x)
			got := im.Fn(x, x)
			if d := golden.Diff(x, want); d != "" || got != n {
				t.Fatalf("%s n=%d same slice: returned %d, %s", im.Name, n, got, d)
			}
			c.Out(got, x)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{8, 31, 100, 256, 1024, 65536} {
		dst, src := make([]byte, n), make([]byte, n)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(dst, src)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				refBlendWords(dst, src)
			}
		})
	}
}
