//go:build arm64 || plan9_record

package bswap

import (
	"encoding/binary"
	"fmt"
	"slices"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(b []byte)

func refSwap(b []byte) {
	for ; len(b) >= 8; b = b[8:] {
		binary.LittleEndian.PutUint64(b, binary.BigEndian.Uint64(b))
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, words := range golden.Lens(70, 127, 128, 129, 500) {
			n := 8 * words
			for k := 0; k < 6; k++ {
				b := golden.Place[byte](k, n)
				if k >= 2 { // unaligned
					b = golden.Off[byte](rng.IntN(64), n)
				}
				golden.Fill(rng, b)
				want := slices.Clone(b)
				refSwap(want)
				c := rec.Case(im.Name, fmt.Sprint("n", n), b)
				im.Fn(b)
				if d := golden.Diff(b, want); d != "" {
					t.Fatalf("%s n=%d k=%d: %s", im.Name, n, k, d)
				}
				c.Out(b)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{8, 24, 104, 256, 4096, 65536} {
		// Short inputs take turns, otherwise every call waits for the stores of the one before.
		rot := 1
		if n <= 256 {
			rot = 64
		}
		x := make([]byte, rot*n)
		golden.Fill(golden.NewRand(1), x)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				at := i % rot * n
				fn(x[at : at+n])
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				at := i % rot * n
				refSwap(x[at : at+n])
			}
		})
	}
}
