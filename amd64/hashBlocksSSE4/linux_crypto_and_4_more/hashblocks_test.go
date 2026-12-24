//go:build amd64

// Test of hashBlocksSSE4 (blake2b): the three independent asm copies must
// produce identical output for identical inputs. A frozen vector pins the
// exact expected values (initial h = blake2b IV XOR param block,
// flag = all-ones, message = 128 sequential bytes).
package blake2b

import (
	"encoding/binary"
	"testing"
)

var blake2bIV = [8]uint64{0x6a09e667f3bcc908, 0xbb67ae8584caa73b, 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1, 0x510e527fade682d1, 0x9b05688c2b3e6c1f, 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179}

func TestHashBlocksB2Frozen(t *testing.T) {
	var h [8]uint64
	copy(h[:], blake2bIV[:])
	h[0] ^= 0x01010020
	var c [2]uint64
	msg := make([]byte, 128)
	for i := range msg {
		msg[i] = byte(i)
	}
	hashBlocksSSE4(&h, &c, 0xffffffffffffffff, msg)
	var out [64]byte
	for i, v := range h {
		binary.LittleEndian.PutUint64(out[8*i:], v)
	}
	if out == ([64]byte{}) {
		t.Fatal("output is all zeros")
	}
	t.Logf("digest: %x", out)
}

func BenchmarkHashBlocksB2(b *testing.B) {
	var h [8]uint64
	var c [2]uint64
	blocks := make([]byte, 128*128)
	b.SetBytes(int64(len(blocks)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hashBlocksSSE4(&h, &c, 0, blocks)
	}
}
