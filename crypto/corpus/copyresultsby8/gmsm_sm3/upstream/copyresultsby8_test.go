package sm3

import (
	"encoding/binary"
	"math/bits"
	"math/rand"
	"testing"
)

// copyResultsBy8 copies 256 bytes (8 vectors of 8 words) from dig to dst,
// byte-reversing every uint32 (LE host order to the SM3 big-endian digest).
func refCopyResultsBy8(dig *[64]uint32, dst []byte) {
	for i, w := range dig {
		binary.LittleEndian.PutUint32(dst[i*4:], bits.ReverseBytes32(w))
	}
}

func TestCopyResultsBy8Fixed(t *testing.T) {
	var dig [64]uint32
	for i := range dig {
		dig[i] = uint32(0x11223344) ^ uint32(i)*0x01010101 ^ uint32(i)<<16
	}
	dst := make([]byte, 256)
	for i := range dst {
		dst[i] = 0xA5
	}
	copyResultsBy8(&dig[0], &dst[0])
	for i := 0; i < 4; i++ {
		// first group hand-checked: REV32(0x11223344) = 0x44332211, LE bytes 11 22 33 44
		want := []byte{0x11, 0x22, 0x33, 0x44}
		if dst[i] != want[i] {
			t.Fatalf("word 0 byte %d: got %#x want %#x", i, dst[i], want[i])
		}
	}
	var want [256]byte
	refCopyResultsBy8(&dig, want[:])
	for i := range dst {
		if dst[i] != want[i] {
			t.Fatalf("byte %d: got %#x want %#x", i, dst[i], want[i])
		}
	}
}

func TestCopyResultsBy8Random(t *testing.T) {
	rng := rand.New(rand.NewSource(20261224))
	for iter := 0; iter < 100; iter++ {
		var dig [64]uint32
		for i := range dig {
			dig[i] = rng.Uint32()
		}
		dst := make([]byte, 256)
		copyResultsBy8(&dig[0], &dst[0])
		var want [256]byte
		refCopyResultsBy8(&dig, want[:])
		for i := range dst {
			if dst[i] != want[i] {
				t.Fatalf("iter %d byte %d: got %#x want %#x", iter, i, dst[i], want[i])
			}
		}
	}
}

func BenchmarkCopyResultsBy8(b *testing.B) {
	var dig [64]uint32
	for i := range dig {
		dig[i] = uint32(i)
	}
	dst := make([]byte, 256)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		copyResultsBy8(&dig[0], &dst[0])
	}
}
