package ws

import (
	"bytes"
	"encoding/binary"
	"math/rand"
	"testing"
)

// refCipher xors the 32-bit little-endian key into every 32-bit word of p,
// which is what both cipherBlocksAVX2 and cipherBlocksSSE2 do (the key is
// broadcast to every 32-bit lane).
func refCipher(p []byte, key uint32) {
	for i := 0; i+3 < len(p); i += 4 {
		binary.LittleEndian.PutUint32(p[i:], binary.LittleEndian.Uint32(p[i:])^key)
	}
}

var cipherKeys = []uint32{0, 0xffffffff, 0x12345678, 0xaabbccdd, 0x00000001}

func testCipherBlocks(t *testing.T, name string, f func(p []byte, key uint32)) {
	t.Helper()

	// Frozen vector: 16 zero bytes xored with 0xaabbccdd.
	in := make([]byte, 16)
	want := []byte{
		0xdd, 0xcc, 0xbb, 0xaa, 0xdd, 0xcc, 0xbb, 0xaa,
		0xdd, 0xcc, 0xbb, 0xaa, 0xdd, 0xcc, 0xbb, 0xaa,
	}
	got := append([]byte(nil), in...)
	f(got, 0xaabbccdd)
	if !bytes.Equal(got, want) {
		t.Fatalf("%s frozen vector: got % x, want % x", name, got, want)
	}

	rng := rand.New(rand.NewSource(3))
	for _, n := range []int{0, 16, 32, 48, 64, 80, 128, 1024, 4096} {
		for _, key := range cipherKeys {
			src := make([]byte, n)
			rng.Read(src)
			// A guard of 32 bytes behind the slice catches writes past the end.
			buf := make([]byte, n+32)
			copy(buf, src)
			for i := n; i < len(buf); i++ {
				buf[i] = 0x5a
			}
			f(buf[:n], key)
			want := append([]byte(nil), src...)
			refCipher(want, key)
			if !bytes.Equal(buf[:n], want) {
				t.Fatalf("%s len %d key %#x: got % x, want % x", name, n, key, buf[:n], want)
			}
			for i := n; i < len(buf); i++ {
				if buf[i] != 0x5a {
					t.Fatalf("%s len %d key %#x: wrote past the end at %d", name, n, key, i)
				}
			}
			// Xoring the same key twice restores the input.
			f(buf[:n], key)
			if !bytes.Equal(buf[:n], src) {
				t.Fatalf("%s len %d key %#x: not an involution", name, n, key)
			}
		}
	}
}

func TestCipherBlocksAVX2(t *testing.T) {
	testCipherBlocks(t, "AVX2", cipherBlocksAVX2)
}

func TestCipherBlocksSSE2(t *testing.T) {
	testCipherBlocks(t, "SSE2", cipherBlocksSSE2)
}

// TestCipherBlocksAgree checks that both instruction-set variants produce the
// same bytes for the same input.
func TestCipherBlocksAgree(t *testing.T) {
	rng := rand.New(rand.NewSource(4))
	for _, n := range []int{16, 64, 144, 1024} {
		src := make([]byte, n)
		rng.Read(src)
		a := append([]byte(nil), src...)
		b := append([]byte(nil), src...)
		cipherBlocksAVX2(a, 0x0badf00d)
		cipherBlocksSSE2(b, 0x0badf00d)
		if !bytes.Equal(a, b) {
			t.Fatalf("len %d: AVX2 % x != SSE2 % x", n, a, b)
		}
	}
}

func benchCipherBlocks(b *testing.B, f func(p []byte, key uint32)) {
	buf := make([]byte, 4096)
	rand.New(rand.NewSource(5)).Read(buf)
	b.SetBytes(int64(len(buf)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		f(buf, 0x12345678)
	}
}

func BenchmarkCipherBlocksAVX2(b *testing.B) { benchCipherBlocks(b, cipherBlocksAVX2) }

func BenchmarkCipherBlocksSSE2(b *testing.B) { benchCipherBlocks(b, cipherBlocksSSE2) }
