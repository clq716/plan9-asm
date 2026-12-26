//go:build arm64 || plan9_record

package asmpkg

import (
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(dst, src []byte, len int)

func refCopySlice(dst, src []byte) {
	for i := 0; i < min(len(dst), len(src)); i++ {
		dst[i] = src[i]
	}
}

// TestPort uses the lengths for which the original stays inside the slices:
// len(src) is a positive multiple of 32 and dst is not shorter.
func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range []int{32, 64, 96, 128, 160, 192, 224, 256, 512, 544, 4096, 5024} {
			for k := 0; k < 8; k++ {
				dst, src := golden.Place[byte](k, n+(k&2)*rng.IntN(40)), golden.Place[byte](k/2, n)
				golden.Fill(rng, dst)
				golden.Fill(rng, src)
				size := n
				if k >= 4 { // the parameter is ignored
					size = rng.IntN(10000) - 5000
				}
				want := append([]byte(nil), dst...)
				refCopySlice(want, src)
				c := rec.Case(im.Name, fmt.Sprint("n", n), dst, src, size)
				im.Fn(dst, src, size)
				if d := golden.Diff(dst, want); d != "" {
					t.Fatalf("%s n=%d k=%d: %s", im.Name, n, k, d)
				}
				c.Out(dst)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{32, 96, 256, 1024, 65536} {
		dst, src := make([]byte, n), make([]byte, n)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(dst, src, n)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				refCopySlice(dst, src)
			}
		})
		golden.Ref(b, "std", label, n, func(N int) {
			for i := 0; i < N; i++ {
				copy(dst, src)
			}
		})
	}
}
