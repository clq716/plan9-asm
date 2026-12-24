//go:build amd64 && !purego

// Blend_amd64.s dispatches on github.com/segmentio/asm/cpu.X86, a uint64
// bitset in which upstream x86.ABI() puts AVX at bit 7 and AVX2 at bit 8; the
// assembly selects its AVX2 path with "BTL $0x08, X86+0(SB)". The module path
// of this directory is that package path, so the reference in the unmodified
// assembly resolves to X86 below and both paths can be exercised.
package mem

import (
	"bytes"
	"fmt"
	"io"
	"math/rand"
	"testing"
)

const x86AVX2 = 1 << 8

// X86 stands in for github.com/segmentio/asm/cpu.X86 (upstream type x86.CPU).
var X86 uint64

// blendRef is the pure Go reference from upstream mem/blend.go: dst |= src.
func BlendRef(dst, src []byte) int {
	switch {
	case len(dst) < len(src):
		src = src[:len(dst)]
	case len(dst) > len(src):
		dst = dst[:len(src)]
	}
	for i := range dst {
		dst[i] |= src[i]
	}

	return len(dst)
}

type BlendCase struct{ dst, src int }

var BlendCases = []BlendCase{
	{0, 0}, {1, 1}, {2, 2}, {3, 3}, {4, 4}, {6, 6}, {8, 8}, {10, 10},
	{31, 31}, {32, 32}, {33, 33}, {64, 64}, {100, 100}, {1024, 1024}, {4096, 4096},
	{5, 3}, {3, 5}, {100, 70}, {70, 100}, {129, 128}, {128, 129}, {257, 256}, {256, 257},
}

func TestBlend(t *testing.T) {
	for _, path := range []struct {
		name string
		x86  uint64
	}{{"avx2", x86AVX2}, {"generic", 0}} {
		t.Run(path.name, func(t *testing.T) {
			for _, c := range BlendCases {
				prng := rand.New(rand.NewSource(int64(c.dst)*4099 + int64(c.src)))
				src := make([]byte, c.src)
				dst := make([]byte, c.dst)
				io.ReadFull(prng, src)
				io.ReadFull(prng, dst)
				exp := append([]byte(nil), dst...)
				want := BlendRef(exp, src)

				X86 = path.x86
				got := Blend(dst, src)
				X86 = 0
				if got != want {
					t.Errorf("dst=%d src=%d: n = %d, want %d", c.dst, c.src, got, want)
				}
				if !bytes.Equal(dst, exp) {
					t.Errorf("dst=%d src=%d: wrong output", c.dst, c.src)
				}
			}
		})
	}
}

func BenchmarkBlend(b *testing.B) {
	X86 = x86AVX2
	defer func() { X86 = 0 }()
	for _, n := range []int{32, 1024, 4096} {
		b.Run(fmt.Sprintf("N=%d", n), func(b *testing.B) {
			dst := make([]byte, n)
			src := make([]byte, n)
			io.ReadFull(rand.New(rand.NewSource(0)), src)
			b.SetBytes(int64(n))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				Blend(dst, src)
			}
		})
	}
}
