//go:build arm64 || plan9_record

package main

import (
	"bytes"
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(input []byte, length int) int

func refCountNewlines(input []byte, length int) (n int) {
	for _, b := range input[:length] {
		if b == '\n' {
			n++
		}
	}
	return n
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		// 127 blocks of 128 bytes fill the byte lanes of the main loop, 128 of 16 those of the original
		for _, n := range golden.Lens(270, 2047, 2048, 2049, 4096+17, 127*128-1, 127*128, 127*128+1, 128*128, 129*128, 40000) {
			for k := 0; k < 6; k++ {
				// newlines after length must not count
				extra := 0
				if k == 1 || k == 4 {
					extra = 1 + rng.IntN(20)
				}
				x := golden.Place[byte](k, n+extra)
				golden.Fill(rng, x)
				switch k {
				case 2, 3: // dense newlines among bytes that differ in one bit
					for i := range x {
						x[i] = '\n' ^ x[i]&1<<(i%8)
					}
				case 4: // only newlines
					for i := range x {
						x[i] = '\n'
					}
				case 5: // only the last byte is one
					for i := range x {
						x[i] = '\n' + 1
					}
					if n > 0 {
						x[n-1] = '\n'
					}
				}
				for i := n; i < len(x); i++ {
					x[i] = '\n'
				}
				c := rec.Case(im.Name, fmt.Sprint("n", n), x, n)
				got := im.Fn(x, n)
				if want := refCountNewlines(x, n); got != want {
					t.Fatalf("%s n=%d k=%d: got %d want %d", im.Name, n, k, got, want)
				}
				c.Out(got)
			}
		}
	})
}

var portSink int

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{8, 31, 100, 256, 1024, 65536} {
		x, sep := make([]byte, n), []byte{'\n'}
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				portSink += fn(x, n)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				portSink += refCountNewlines(x, n)
			}
		})
		golden.Ref(b, "std", label, n, func(N int) {
			for i := 0; i < N; i++ {
				portSink += bytes.Count(x, sep)
			}
		})
	}
}
