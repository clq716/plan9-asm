//go:build amd64 && !appengine

// Differential test of fillLeastSignificant16bitsVector against a pure Go
// reference: the 32-bit values mask + 64*word + bit for every set bit.
package roaring

import (
	"math/bits"
	"math/rand"
	"testing"
)

const (
	flGuardWords = 8
	flGuardValue = 0xDEADBEEF
)

// refFillLeast16 returns the values the kernel writes, in order.
func refFillLeast16(bitmap []uint64, mask uint32) []uint32 {
	var out []uint32
	for i, w := range bitmap {
		base := mask + uint32(i)*64
		for w != 0 {
			out = append(out, base+uint32(bits.TrailingZeros64(w)))
			w &= w - 1
		}
	}
	return out
}

func flRandomBitmap(words int, seed int64, density int) []uint64 {
	prng := rand.New(rand.NewSource(seed))
	b := make([]uint64, words)
	for i := range b {
		for j := 0; j < 64; j++ {
			if prng.Intn(100) < density {
				b[i] |= 1 << uint(j)
			}
		}
	}
	return b
}

func TestFillLeastSignificant16bitsVector(t *testing.T) {
	for _, words := range []int{0, 1, 2, 3, 8, 64} {
		for _, density := range []int{0, 1, 50, 100} {
			bitmap := flRandomBitmap(words, int64(words*100+density), density)
			want := refFillLeast16(bitmap, 0x10000)
			pos := 3

			x := make([]uint32, pos+len(want)+flGuardWords)
			for i := range x {
				x[i] = flGuardValue
			}
			got := fillLeastSignificant16bitsVector(bitmap, x[:pos+len(want)], pos, 0x10000)
			if got != pos+len(want) {
				t.Fatalf("words=%d density=%d: returned %d, want %d", words, density, got, pos+len(want))
			}
			for i := 0; i < pos; i++ {
				if x[i] != flGuardValue {
					t.Fatalf("words=%d density=%d: clobbered x[%d] before pos", words, density, i)
				}
			}
			for i := range want {
				if x[pos+i] != want[i] {
					t.Fatalf("words=%d density=%d: x[%d] = %#x, want %#x",
						words, density, pos+i, x[pos+i], want[i])
				}
			}
			for i := pos + len(want); i < len(x); i++ {
				if x[i] != flGuardValue {
					t.Fatalf("words=%d density=%d: wrote %#x past the end at index %d",
						words, density, x[i], i)
				}
			}

			if len(want) == 0 {
				continue
			}
			short := make([]uint32, pos+len(want)-1+flGuardWords)
			for i := range short {
				short[i] = flGuardValue
			}
			if got := fillLeastSignificant16bitsVector(bitmap, short[:pos+len(want)-1], pos, 0x10000); got != -1 {
				t.Fatalf("words=%d density=%d: returned %d for a short x, want -1", words, density, got)
			}
			for i := pos + len(want) - 1; i < len(short); i++ {
				if short[i] != flGuardValue {
					t.Fatalf("words=%d density=%d: wrote %#x past the end at index %d",
						words, density, short[i], i)
				}
			}
		}
	}
}

func TestFillLeastSignificant16bitsVectorKnownValues(t *testing.T) {
	// word0 = 0x0f -> 0x1000..0x1003, word1 = 0x8000000000000000 ->
	// 0x1000 + 64 (word offset) + 63 (bit) = 0x107f.
	bitmap := []uint64{0x0f, 0x8000000000000000}
	want := []uint32{0x1000, 0x1001, 0x1002, 0x1003, 0x107f}
	x := make([]uint32, 2+len(want))
	for i := range x {
		x[i] = flGuardValue
	}
	if got := fillLeastSignificant16bitsVector(bitmap, x, 2, 0x1000); got != 2+len(want) {
		t.Fatalf("returned %d, want %d", got, 2+len(want))
	}
	if x[0] != flGuardValue || x[1] != flGuardValue {
		t.Fatalf("clobbered x[:2]: %#x %#x", x[0], x[1])
	}
	for i := range want {
		if x[2+i] != want[i] {
			t.Fatalf("x[%d] = %#x, want %#x", 2+i, x[2+i], want[i])
		}
	}
}

func BenchmarkFillLeastSignificant16bitsVector(b *testing.B) {
	bitmap := flRandomBitmap(1024, 1, 50)
	card := 0
	for _, w := range bitmap {
		card += bits.OnesCount64(w)
	}
	x := make([]uint32, card)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fillLeastSignificant16bitsVector(bitmap, x, 0, 0)
	}
}
