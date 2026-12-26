//go:build arm64 || plan9_record

package farm

import (
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(s []byte) uint32

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(200, 255, 256, 257, 1000, 4096) {
			for k := 0; k < 8; k++ {
				p := golden.Place[byte](k, n)
				if k >= 6 {
					p = golden.Off[byte](2*k-11, n) // not aligned
				}
				golden.Fill(rng, p)
				if k == 2 || k == 3 {
					for i := range p {
						p[i] = byte(-(k & 1))
					}
				}
				want := refFingerprint32(p)
				c := rec.Case(im.Name, fmt.Sprint("n", n), p)
				got := im.Fn(p)
				if got != want {
					t.Fatalf("%s n=%d k=%d: %#x, want %#x", im.Name, n, k, got, want)
				}
				c.Out(got)
			}
		}
	})
}

var portSink uint32

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{3, 8, 20, 48, 100, 256, 1024, 65536} {
		p := make([]byte, n)
		golden.Fill(golden.NewRand(2), p)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				portSink += fn(p)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				portSink += refFingerprint32(p)
			}
		})
	}
}
