//go:build amd64 && !appengine

// Differential test of fillArrayVector against a pure Go reference: the set
// bit positions of every word of the bitmap container, in increasing order.
package roaring

import (
	"math/bits"
	"math/rand"
	"testing"
)

const (
	faGuardWords = 8
	faGuardValue = 0xA5A5
)

// refFillArray decodes a bitmap container into the sorted list of the
// positions of its set bits.
func refFillArray(bitmap []uint64) []uint16 {
	var out []uint16
	for i, w := range bitmap {
		for w != 0 {
			out = append(out, uint16(i*64+bits.TrailingZeros64(w)))
			w &= w - 1
		}
	}
	return out
}

func faCardinality(bitmap []uint64) int {
	n := 0
	for _, w := range bitmap {
		n += bits.OnesCount64(w)
	}
	return n
}

func faRandomBitmap(words int, seed int64, density int) []uint64 {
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

func TestFillArrayVector(t *testing.T) {
	for _, words := range []int{0, 1, 2, 3, 8, 64, 1024} {
		for _, density := range []int{0, 1, 50, 100} {
			bitmap := faRandomBitmap(words, int64(words*100+density), density)
			want := refFillArray(bitmap)
			card := faCardinality(bitmap)
			if len(want) != card {
				t.Fatalf("reference produced %d values, cardinality is %d", len(want), card)
			}

			container := make([]uint16, card)
			if ok := fillArrayVector(bitmap, container); !ok {
				t.Fatalf("words=%d density=%d: returned false, want true", words, density)
			}
			for i := range want {
				if container[i] != want[i] {
					t.Fatalf("words=%d density=%d: value %d = %d, want %d",
						words, density, i, container[i], want[i])
				}
			}

			if card == 0 {
				continue
			}
			guarded := make([]uint16, card-1+faGuardWords)
			for i := range guarded {
				guarded[i] = faGuardValue
			}
			if ok := fillArrayVector(bitmap, guarded[:card-1]); ok {
				t.Fatalf("words=%d density=%d: returned true for a one-element-short container", words, density)
			}
			for i := card - 1; i < len(guarded); i++ {
				if guarded[i] != faGuardValue {
					t.Fatalf("words=%d density=%d: wrote %d past the end at index %d",
						words, density, guarded[i], i)
				}
			}
		}
	}
}

func TestFillArrayVectorSparseAndDenseWords(t *testing.T) {
	// Word shapes that exercise the >32 values per word path and the all-zero
	// word skip.
	bitmap := []uint64{
		0,
		0xffffffffffffffff,
		0x8000000000000001,
		0,
		0x00000000ffffffff,
		0xffffffff00000000,
	}
	want := refFillArray(bitmap)
	container := make([]uint16, len(want))
	if ok := fillArrayVector(bitmap, container); !ok {
		t.Fatal("returned false, want true")
	}
	for i := range want {
		if container[i] != want[i] {
			t.Fatalf("value %d = %d, want %d", i, container[i], want[i])
		}
	}
}

func BenchmarkFillArrayVector(b *testing.B) {
	bitmap := faRandomBitmap(1024, 1, 50)
	container := make([]uint16, faCardinality(bitmap))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fillArrayVector(bitmap, container)
	}
}

func BenchmarkFillArrayVectorSparse(b *testing.B) {
	bitmap := faRandomBitmap(1024, 2, 1)
	container := make([]uint16, faCardinality(bitmap))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fillArrayVector(bitmap, container)
	}
}
