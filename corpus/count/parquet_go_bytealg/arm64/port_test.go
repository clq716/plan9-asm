//go:build arm64 || plan9_record

package bytealg

import (
	"bytes"
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func([]byte, byte) int

func refCount(data []byte, value byte) (n int) {
	for _, b := range data {
		if b == value {
			n++
		}
	}
	return n
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(140, 255, 256, 257, 511, 512, 700, 1025, 5000) {
			for k := 0; k < 6; k++ {
				x := golden.Place[byte](k, n)
				golden.Fill(rng, x)
				value := byte(rng.Uint32())
				switch k {
				case 2, 3: // dense matches
					for i := range x {
						x[i] = value ^ x[i]&1
					}
				case 4: // everything matches
					for i := range x {
						x[i] = value
					}
				case 5: // only the last byte matches
					for i := range x {
						x[i] = value + 1
					}
					if n > 0 {
						x[n-1] = value
					}
				}
				c := rec.Case(im.Name, fmt.Sprint("n", n), x, value)
				got := im.Fn(x, value)
				if want := refCount(x, value); got != want {
					t.Fatalf("%s n=%d k=%d: got %d want %d", im.Name, n, k, got, want)
				}
				c.Out(got)
			}
		}
	})
}

var sink int

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{8, 32, 256, 1024, 65536} {
		x, sep := make([]byte, n), []byte{1}
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				sink += fn(x, 1)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				sink += refCount(x, 1)
			}
		})
		golden.Ref(b, "std", label, n, func(N int) {
			for i := 0; i < N; i++ {
				sink += bytes.Count(x, sep)
			}
		})
	}
}
