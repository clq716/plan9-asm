package decoder

import (
	"math/rand"
	"testing"
	"unsafe"
)

// scanMasks layout per asm: four uint64 masks at offsets 0/8/16/24.
type scanMasks struct {
	quote     uint64 // bytes == 0x22
	backslash uint64 // bytes == 0x5c
	open      uint64 // bytes == 0x5b after folding with 0xdf ('[' and '{')
	close     uint64 // bytes == 0x5d after folding with 0xdf (']' and '}')
}

func refScan(buf []byte, m *scanMasks) {
	*m = scanMasks{}
	for i, c := range buf {
		folded := c & 0xdf
		if c == 0x22 {
			m.quote |= 1 << uint(i)
		}
		if c == 0x5c {
			m.backslash |= 1 << uint(i)
		}
		if folded == 0x5b {
			m.open |= 1 << uint(i)
		}
		if folded == 0x5d {
			m.close |= 1 << uint(i)
		}
	}
}

func TestScanBlockAVX2Fixed(t *testing.T) {
	buf := make([]byte, 64)
	buf[0] = '"'
	buf[7] = '\\'
	buf[31] = '['
	buf[32] = '{'
	buf[33] = ']'
	buf[63] = '}'
	var got, want scanMasks
	refScan(buf, &want)
	scanBlockAVX2(unsafe.Pointer(&buf[0]), &got)
	if got != want {
		t.Fatalf("fixed: got %+v want %+v", got, want)
	}
	// explicit expectations for the folded braces
	if got.open&(1<<31) == 0 || got.open&(1<<32) == 0 {
		t.Fatalf("open mask missing '[' and '{' bits: %#x", got.open)
	}
	if got.close&(1<<33) == 0 || got.close&(1<<63) == 0 {
		t.Fatalf("close mask missing ']' and '}' bits: %#x", got.close)
	}
	if got.quote&(1<<0) == 0 || got.backslash&(1<<7) == 0 {
		t.Fatalf("quote/backslash bits wrong: %#x/%#x", got.quote, got.backslash)
	}
}

func TestScanBlockAVX2Random(t *testing.T) {
	rng := rand.New(rand.NewSource(20261230))
	pool := []byte{'"', '\\', '[', ']', '{', '}', 'a', 0x00, 0x22, 0x5c, 0x7b, 0x7d}
	for iter := 0; iter < 200; iter++ {
		buf := make([]byte, 64)
		for i := range buf {
			buf[i] = pool[rng.Intn(len(pool))]
		}
		var got, want scanMasks
		refScan(buf, &want)
		scanBlockAVX2(unsafe.Pointer(&buf[0]), &got)
		if got != want {
			t.Fatalf("iter %d: got %+v want %+v", iter, got, want)
		}
	}
}

func BenchmarkScanBlockAVX2(b *testing.B) {
	buf := make([]byte, 64)
	for i := range buf {
		buf[i] = byte(i)
	}
	var m scanMasks
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		scanBlockAVX2(unsafe.Pointer(&buf[0]), &m)
	}
}
