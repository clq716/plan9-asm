//go:build arm64 || plan9_record

// Origin: refOp from cloudflare/circl, sign/internal/dilithium/pack.go (BSD-3-Clause).

package dilithium

import (
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(p *[256]uint32, buf *byte)

// refOp is packLe16Generic of circl.
func refOp(p *[256]uint32, buf []byte) {
	for i := range buf {
		buf[i] = byte(p[2*i]) | byte(p[2*i+1])<<4
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		run := func(k int, group string, set func(i int) uint32) {
			t.Helper()
			p, buf := golden.Place[uint32](k, 256), golden.Place[byte](k/2, 128)
			for i := range p {
				p[i] = set(i)
			}
			x := (*[256]uint32)(p)
			dst := &buf[0]
			want := make([]byte, 128)
			refOp(x, want)
			c := rec.Case(im.Name, group, p)
			im.Fn(x, dst)
			if d := golden.Diff(buf, want); d != "" {
				t.Fatalf("%s %s k=%d: %s", im.Name, group, k, d)
			}
			c.Out(buf)
		}
		for k := 0; k < 48; k++ {
			run(k, "random", func(int) uint32 { return rng.Uint32N(16) })
		}
		for k := 0; k < 256; k++ { // one coefficient reaches only its own four bits
			run(k, "single", func(i int) uint32 {
				if i == k {
					return 15
				}
				return 0
			})
		}
	})
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	x, buf := new([256]uint32), new([128]byte)
	for i := range x {
		x[i] = rng.Uint32N(16)
	}
	golden.Bench(b, impls, "n=256", 1024, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(x, &buf[0])
		}
	})
	golden.Ref(b, "go", "n=256", 1024, func(N int) {
		for i := 0; i < N; i++ {
			refOp(x, buf[:])
		}
	})
}
