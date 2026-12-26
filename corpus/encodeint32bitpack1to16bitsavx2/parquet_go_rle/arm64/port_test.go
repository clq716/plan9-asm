//go:build arm64 || plan9_record

package rle

import (
	"encoding/binary"
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(dst []byte, src [][8]int32, bitWidth uint) int

// refPut writes the low w bits of v at bit position pos, one by one.
func refPut(dst []byte, pos, w int, v uint64) {
	for j := 0; j < w; j++ {
		dst[(pos+j)/8] = dst[(pos+j)/8]&^(1<<((pos+j)%8)) | byte(v>>j&1)<<((pos+j)%8)
	}
}

// portPack is the plain Go version for the benchmark.
func portPack(dst []byte, src [][8]int32, w uint) int {
	mask := uint32(1)<<w - 1
	for i := range src {
		s := &src[i]
		lo := uint64(uint32(s[0])&mask) | uint64(uint32(s[1])&mask)<<(w&63) | uint64(uint32(s[2])&mask)<<(2*w&63) | uint64(uint32(s[3])&mask)<<(3*w&63)
		hi := uint64(uint32(s[4])&mask) | uint64(uint32(s[5])&mask)<<(w&63) | uint64(uint32(s[6])&mask)<<(2*w&63) | uint64(uint32(s[7])&mask)<<(3*w&63)
		binary.LittleEndian.PutUint64(dst[uint(i)*w:], lo|hi<<(4*w))
		binary.LittleEndian.PutUint64(dst[uint(i)*w+8:], hi>>(64-4*w))
	}
	return len(src) * int(w)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for w := 1; w <= 16; w++ {
			for _, n := range golden.Lens(14, 23, 40) {
				for k := 0; k < 3; k++ {
					size := 0
					if n > 0 {
						size = (n-1)*w + 16 // every group is written as 16 bytes, filled up with zeros
					}
					dst, src := golden.Place[byte](k, size), golden.Place[[8]int32](k+n, n)
					for i := range src {
						golden.Fill(rng, src[i][:]) // bits above the width must be ignored
						for j := range src[i] {
							if k == 1 { // fields with all bits set next to empty ones
								src[i][j] = -(src[i][j] & 1)
							}
						}
					}
					want := make([]byte, size)
					for i := range src {
						for j, v := range src[i] {
							refPut(want, (8*i+j)*w, w, uint64(v))
						}
					}
					fast := make([]byte, size)
					portPack(fast, src, uint(w))
					c := rec.Case(im.Name, fmt.Sprint("w", w), src, w)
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
	for _, n := range []int{1, 4, 128, 2048} {
		for _, w := range []uint{3, 11} {
			src, dst := make([][8]int32, n), make([]byte, n*16+16)
			label := fmt.Sprintf("groups=%d/w=%d", n, w)
			golden.Bench(b, impls, label, n*32, func(fn portFn, N int) {
				for i := 0; i < N; i++ {
					fn(dst, src, w)
				}
			})
			golden.Ref(b, "go", label, n*32, func(N int) {
				for i := 0; i < N; i++ {
					portPack(dst, src, w)
				}
			})
		}
	}
}
