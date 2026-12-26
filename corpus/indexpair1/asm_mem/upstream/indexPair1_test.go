package mem

import (
	"bytes"
	"testing"
)

// cpuX86 mirrors the upstream segmentio/asm cpu.X86 layout (flag bytes);
// the asm gates on byte0 bit8. Module path is set to
// github.com/segmentio/asm/cpu so the fully-qualified relocation resolves.
type cpuFeatures struct{ flags [2]uint64 }

var X86 = cpuFeatures{flags: [2]uint64{0x100, 0}}

// refIndexPair1: index of the first adjacent pair of equal bytes, or -1.
func refIndexPair1(b []byte) int {
	for i := 0; i+1 < len(b); i++ {
		if b[i] == b[i+1] {
			return i
		}
	}
	return -1
}

func TestIndexPair1(t *testing.T) {
	rng := uint64(12345)
	cases := [][]byte{{}, {7}, {1, 2}, {1, 1}, {1, 2, 2, 3}, {5, 6, 7, 7, 8}, make([]byte, 128), {1, 2, 3, 4}}
	for i := 0; i < 200; i++ {
		n := int(rng % 200)
		rng = rng*6364136223846793005 + 1442695040888963407
		b := make([]byte, n)
		for j := range b {
			rng = rng*6364136223846793005 + 1442695040888963407
			b[j] = byte(rng >> 40)
		}
		cases = append(cases, b)
	}
	for ci, b := range cases {
		got := indexPair1(b)
		want := refIndexPair1(b)
		if got != want {
			t.Fatalf("case %d: indexPair1 = %d, want %d (b[:8]=%v)", ci, got, want, b[:min(len(b), 8)])
		}
	}
	// document the semantic with a known case
	if got := indexPair1([]byte{1, 2, 2, 3}); got != 1 {
		t.Fatalf("adjacent pair index = %d, want 1", got)
	}
	if got := indexPair1([]byte{1, 2}); got != -1 {
		t.Fatalf("no pair = %d, want -1", got)
	}
	_ = bytes.MinRead
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func BenchmarkIndexPair1(b *testing.B) {
	buf := make([]byte, 4096)
	b.SetBytes(4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		indexPair1(buf)
	}
}