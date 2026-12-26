//go:build arm64 || plan9_record

package bytealg

import (
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(dst []byte, src byte)

// refBroadcast is the definition and also the plain Go version of the benchmark.
func refBroadcast(dst []byte, src byte) {
	for i := range dst {
		dst[i] = src
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(200, 255, 256, 257, 1000, 4096) {
			for k := 0; k < 5; k++ {
				dst := golden.Place[byte](k, n)
				if k > 1 { // guard bytes on both sides, any alignment
					dst = golden.Off[byte](rng.IntN(64), n)
				}
				v := byte(rng.Uint32())
				want := make([]byte, n)
				refBroadcast(want, v)
				c := rec.Case(im.Name, fmt.Sprint("n", n), n, v)
				im.Fn(dst, v)
				if d := golden.Diff(dst, want); d != "" {
					t.Fatalf("%s n=%d k=%d: %s", im.Name, n, k, d)
				}
				c.Out(dst)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{5, 31, 50, 200, 1024, 65536} {
		dst := make([]byte, n)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(dst, byte(i))
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				refBroadcast(dst, byte(i))
			}
		})
	}
}
