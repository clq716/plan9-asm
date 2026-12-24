//go:build amd64 && !appengine

// Differential test of fillArrayANDVector against a pure Go reference: the set
// bit positions of bitmap1 AND bitmap2, word by word.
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

func refFillArrayAND(bitmap1, bitmap2 []uint64) []uint16 {
	var out []uint16
	for i, w := range bitmap1 {
		w &= bitmap2[i]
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

func TestFillArrayANDVector(t *testing.T) {
	for _, words := range []int{0, 1, 2, 3, 8, 64, 1024} {
		for _, density := range []int{0, 1, 50, 100} {
			b1 := faRandomBitmap(words, int64(words*100+density), density)
			b2 := faRandomBitmap(words, int64(words*100+density)+1, density)
			want := refFillArrayAND(b1, b2)
			card := faCardinality(b1)
			if card < len(want) {
				t.Fatalf("cardinality %d smaller than reference length %d", card, len(want))
			}

			container := make([]uint16, len(want))
			if ok := fillArrayANDVector(container, b1, b2); !ok {
				t.Fatalf("words=%d density=%d: returned false, want true", words, density)
			}
			for i := range want {
				if container[i] != want[i] {
					t.Fatalf("words=%d density=%d: value %d = %d, want %d",
						words, density, i, container[i], want[i])
				}
			}

			if len(want) == 0 {
				continue
			}
			guarded := make([]uint16, len(want)-1+faGuardWords)
			for i := range guarded {
				guarded[i] = faGuardValue
			}
			if ok := fillArrayANDVector(guarded[:len(want)-1], b1, b2); ok {
				t.Fatalf("words=%d density=%d: returned true for a one-element-short container", words, density)
			}
			for i := len(want) - 1; i < len(guarded); i++ {
				if guarded[i] != faGuardValue {
					t.Fatalf("words=%d density=%d: wrote %d past the end at index %d",
						words, density, guarded[i], i)
				}
			}
		}
	}
}

func TestFillArrayANDVectorKnownWords(t *testing.T) {
	// word0: 0xff & 0x0f = 0x0f -> bits 0..3
	// word1: 0xf0 & 0xff = 0xf0 -> bits 4..7
	// word2: 0x0f & 0xf0 = 0x00 -> nothing
	b1 := []uint64{0xff, 0xf0, 0x0f}
	b2 := []uint64{0x0f, 0xff, 0xf0}
	want := []uint16{0, 1, 2, 3, 68, 69, 70, 71}
	container := make([]uint16, len(want))
	if ok := fillArrayANDVector(container, b1, b2); !ok {
		t.Fatal("returned false, want true")
	}
	if len(container) != len(want) {
		t.Fatalf("container length %d, want %d", len(container), len(want))
	}
	for i := range want {
		if container[i] != want[i] {
			t.Fatalf("value %d = %d, want %d", i, container[i], want[i])
		}
	}
}

func BenchmarkFillArrayANDVector(b *testing.B) {
	b1 := faRandomBitmap(1024, 1, 50)
	b2 := faRandomBitmap(1024, 2, 50)
	container := make([]uint16, faCardinality(b1))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fillArrayANDVector(container, b1, b2)
	}
}
