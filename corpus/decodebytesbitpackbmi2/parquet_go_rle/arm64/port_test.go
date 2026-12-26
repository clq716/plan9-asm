//go:build arm64 || plan9_record

package rle

import (
	"encoding/binary"
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(dst, src []byte, count, bitWidth uint)

// refUnpack collects every value bit by bit.
func refUnpack(dst, src []byte, w int) {
	for i := range dst {
		dst[i] = 0
		for j := 0; j < w; j++ {
			dst[i] |= src[(i*w+j)/8] >> ((i*w + j) % 8) & 1 << j
		}
	}
}

// portUnpack is the plain Go version for the benchmark: each group of w bytes
// is spread in three steps.
func portUnpack(dst, src []byte, count, w uint) {
	m0 := uint64(0x0101010101010101) * (1<<w - 1)
	m1 := uint64(0x0000000100000001) * (1<<(2*w) - 1)
	m2 := uint64(1)<<(4*w) - 1
	d := 8 - w
	for ; count >= 8; count -= 8 {
		var x uint64
		if len(src) >= 8 {
			x = binary.LittleEndian.Uint64(src)
		} else {
			for i, b := range src {
				x |= uint64(b) << (8 * i)
			}
		}
		x = x&m2 | x>>(4*w&63)&m2<<32
		x = x&m1 | x&(m1<<(2*w))<<(2*d)
		x = x&(m0&0x00ff00ff00ff00ff) | x>>w&(m0&0x00ff00ff00ff00ff)<<8
		binary.LittleEndian.PutUint64(dst, x)
		dst, src = dst[8:], src[w:]
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for w := 0; w <= 8; w++ {
			for _, n := range golden.Lens(34, 65, 100) {
				for k := 0; k < 3; k++ {
					// exactly the needed bytes on both sides; count is rounded down
					dst, src := golden.Place[byte](k, 8*n), golden.Place[byte](k+n, n*w)
					golden.Fill(rng, src)
					if k == 1 {
						for i := range src {
							src[i] = -(src[i] & 1)
						}
					}
					count := uint(8*n + rng.IntN(8))
					want := make([]byte, 8*n)
					refUnpack(want, src, w)
					fast := make([]byte, 8*n)
					portUnpack(fast, src, count, uint(w))
					c := rec.Case(im.Name, fmt.Sprintf("w%d/k%d", w, k), src, count, w)
					im.Fn(dst, src, count, uint(w))
					if d := golden.Diff(dst, want); d != "" {
						t.Fatalf("%s w=%d n=%d: %s", im.Name, w, n, d)
					}
					if d := golden.Diff(fast, want); d != "" {
						t.Fatalf("portUnpack w=%d n=%d: %s", w, n, d)
					}
					c.Out(dst)
				}
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, c := range []struct{ n, w uint }{{8, 3}, {64, 3}, {120, 1}, {1024, 0}, {1024, 3}, {1024, 8}, {65536, 3}} {
		src, dst := make([]byte, c.n), make([]byte, c.n)
		label := fmt.Sprintf("count=%d/w=%d", c.n, c.w)
		golden.Bench(b, impls, label, int(c.n), func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(dst, src, c.n, c.w)
			}
		})
		golden.Ref(b, "go", label, int(c.n), func(N int) {
			for i := 0; i < N; i++ {
				portUnpack(dst, src, c.n, c.w)
			}
		})
	}
}
