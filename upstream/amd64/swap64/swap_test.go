package bswap

import (
	"encoding/binary"
	"math/rand"
	"testing"
)

// X86 stands in for github.com/segmentio/asm/cpu.X86 (upstream x86.CPU
// bitset): bit 8 is AVX2, which this assembly tests to select its fast path.
// The directory's go.mod module path is the upstream cpu package path, so
// the unmodified assembly reference resolves here.
var X86 uint64 = 1 << 8

func refSwap64(b []byte) {
	for i := 0; i+8 <= len(b); i += 8 {
		q := binary.BigEndian.Uint64(b[i:])
		binary.LittleEndian.PutUint64(b[i:], q)
	}
}

func TestSwap64(t *testing.T) {
	rng := rand.New(rand.NewSource(443))
	for iter := 0; iter < 100; iter++ {
		n := 8 * (1 + rng.Intn(32))
		buf := make([]byte, n+16)
		rng.Read(buf[:n])
		want := append([]byte(nil), buf[:n]...)
		refSwap64(want)
		for i := n; i < len(buf); i++ {
			buf[i] = 0xA5
		}
		swap64(buf[:n])
		for i := 0; i < n; i++ {
			if buf[i] != want[i] {
				t.Fatalf("iter %d byte %d: got %#x want %#x", iter, i, buf[i], want[i])
			}
		}
		for i := n; i < len(buf); i++ {
			if buf[i] != 0xA5 {
				t.Fatalf("iter %d: overwrote %d", iter, i)
			}
		}
	}
	// fixed vector: qword 0x0102030405060708 -> reversed
	buf := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	swap64(buf)
	want := []byte{8, 7, 6, 5, 4, 3, 2, 1}
	for i := range want {
		if buf[i] != want[i] {
			t.Fatalf("fixed: %v", buf)
		}
	}
}

func BenchmarkSwap64(b *testing.B) {
	buf := make([]byte, 4096)
	rng := rand.New(rand.NewSource(444))
	rng.Read(buf)
	b.SetBytes(4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		swap64(buf)
	}
}
