package checksum

import (
	"math/rand"
	"testing"
)

// gvisor tcpip/checksum.Checksum semantics: the result is the FOLDED
// one's-complement sum WITHOUT the final complement (callers apply ~).
// The asm sums little-endian words and byte-swaps the folded result to
// recover the on-wire byte order, so the reference sums big-endian words
// with the initial seed byte-swapped in.
func swap16(v uint16) uint16 {
	return v<<8 | v>>8
}

func refChecksum(buf []byte, initial uint16) uint16 {
	sum := uint32(swap16(initial))
	for len(buf) >= 2 {
		sum += uint32(buf[0]) | uint32(buf[1])<<8
		buf = buf[2:]
	}
	if len(buf) == 1 {
		sum += uint32(buf[0])
	}
	for sum>>16 != 0 {
		sum = sum>>16 + sum&0xffff
	}
	return swap16(uint16(sum))
}

func TestChecksumAVX2(t *testing.T) {
	rng := rand.New(rand.NewSource(452))
	for iter := 0; iter < 200; iter++ {
		n := rng.Intn(300)
		buf := make([]byte, n)
		rng.Read(buf)
		initial := uint16(rng.Uint32())
		got := checksumAVX2(buf, initial)
		want := refChecksum(buf, initial)
		if got != want {
			t.Fatalf("iter %d n=%d: got %#x want %#x", iter, n, got, want)
		}
	}
	// fixed vector, little-endian words: 00 01 f2 03 f4 f5 f6 f7 initial 0 -> 0x0d22
	if got := checksumAVX2([]byte{0x00, 0x01, 0xf2, 0x03, 0xf4, 0xf5, 0xf6, 0xf7}, 0); got != 0xddf2 {
		t.Fatalf("fixed: got %#x want 0xddf2", got)
	}
}

func BenchmarkChecksumAVX2(b *testing.B) {
	buf := make([]byte, 4096)
	rng := rand.New(rand.NewSource(453))
	rng.Read(buf)
	b.SetBytes(4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		checksumAVX2(buf, 0)
	}
}
