//go:build arm64 || plan9_record

package swizzle

import (
	"encoding/binary"
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(p []byte)

// refSwap exchanges bytes 0 and 2 of every pixel.
func refSwap(dst, src []byte) {
	for i := 0; i+4 <= len(src); i += 4 {
		dst[i], dst[i+1], dst[i+2], dst[i+3] = src[i+2], src[i+1], src[i], src[i+3]
	}
}

// refFast is the best plain Go version, two pixels at a time.
func refFast(dst, src []byte) {
	dst = dst[:len(src)]
	for len(src) >= 8 {
		v := binary.LittleEndian.Uint64(src)
		binary.LittleEndian.PutUint64(dst, v&0xff000000ff000000|v>>16&0xff000000ff|v&0xff000000ff00|v&0xff000000ff<<16)
		src, dst = src[8:], dst[8:]
	}
	refSwap(dst, src)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(290, 511, 512, 1000, 1024, 4096) {
			for k := 0; k < 3; k++ {
				p := golden.Place[byte](k, n)
				if k == 2 {
					p = golden.Off[byte](rng.IntN(64), n)
				}
				golden.Fill(rng, p)
				want := append([]byte(nil), p...)
				if n%16 == 0 { // any other length is a no-op
					refSwap(want, append([]byte(nil), p...))
				}
				c := rec.Case(im.Name, fmt.Sprint("n", n/8), p)
				im.Fn(p)
				if d := golden.Diff(p, want); d != "" {
					t.Fatalf("%s n=%d k=%d: %s", im.Name, n, k, d)
				}
				c.Out(p)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{16, 48, 240, 1024, 65536} {
		label, p := fmt.Sprint("n=", n), make([]byte, n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(p)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				refFast(p, p)
			}
		})
	}
}
