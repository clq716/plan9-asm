//go:build arm64 || plan9_record

package rle

import (
	"encoding/binary"
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(dst []byte, src []uint64, bitWidth uint) int

// refPut writes the low w bits of v at bit position pos, one by one.
func refPut(dst []byte, pos, w int, v uint64) {
	for j := 0; j < w; j++ {
		dst[(pos+j)/8] = dst[(pos+j)/8]&^(1<<((pos+j)%8)) | byte(v>>j&1)<<((pos+j)%8)
	}
}

// portPack is the plain Go version for the benchmark: neighbours are joined in
// three steps.
func portPack(dst []byte, src []uint64, w uint) int {
	m0 := uint64(0x0101010101010101) * (1<<w - 1)
	d := (8 - w) & 63
	for i, x := range src {
		x &= m0
		x = x&0x00ff00ff00ff00ff | x&0xff00ff00ff00ff00>>d
		x = x&0x0000ffff0000ffff | x&0xffff0000ffff0000>>(2*d&63)
		x = x&0xffffffff | x>>32<<(4*w&63)
		binary.LittleEndian.PutUint64(dst[uint(i)*w:], x)
	}
	return len(src) * int(w)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for w := 1; w <= 8; w++ {
			for _, n := range golden.Lens(34, 65, 100) {
				for k := 0; k < 3; k++ {
					size := 0
					if n > 0 {
						size = (n-1)*w + 8 // every word is written as 8 bytes, filled up with zeros
					}
					dst, src := golden.Place[byte](k, size), golden.Place[uint64](k+n, n)
					golden.Fill(rng, src) // bits above the width must be ignored
					if k == 1 {           // fields with all bits set next to empty ones
						for i := range src {
							src[i] = src[i] & 0x0101010101010101 * 255
						}
					}
					want := make([]byte, size)
					for i, x := range src {
						for j := 0; j < 8; j++ {
							refPut(want, (8*i+j)*w, w, x>>(8*j))
						}
					}
					fast := make([]byte, size)
					portPack(fast, src, uint(w))
					c := rec.Case(im.Name, fmt.Sprintf("w%d/k%d", w, k), src, w)
					got := im.Fn(dst, src, uint(w))
					if got != n*w {
						t.Fatalf("%s w=%d n=%d: returned %d", im.Name, w, n, got)
					}
					if d := golden.Diff(dst, want); d != "" {
						t.Fatalf("%s w=%d n=%d: %s", im.Name, w, n, d)
					}
					if d := golden.Diff(fast, want); d != "" {
						t.Fatalf("portPack w=%d n=%d: %s", w, n, d)
					}
					c.Out(dst, got)
				}
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, c := range []struct {
		n int
		w uint
	}{{1, 3}, {8, 3}, {20, 1}, {128, 3}, {128, 8}, {8192, 3}} {
		src, dst := make([]uint64, c.n), make([]byte, c.n*8+8)
		label := fmt.Sprintf("words=%d/w=%d", c.n, c.w)
		golden.Bench(b, impls, label, c.n*8, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(dst, src, c.w)
			}
		})
		golden.Ref(b, "go", label, c.n*8, func(N int) {
			for i := 0; i < N; i++ {
				portPack(dst, src, c.w)
			}
		})
	}
}
