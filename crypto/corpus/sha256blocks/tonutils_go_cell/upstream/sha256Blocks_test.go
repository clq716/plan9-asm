package cell

import (
	"crypto/sha256"
	"encoding/binary"
	"math/rand"
	"testing"
)

// Hash is the 8-word SHA-256 state (upstream tvm/cell Hash type).
type Hash [8]uint32

// sha256IV is the FIPS 180-4 initial state.
var sha256K = [64]uint32{
	0x428a2f98, 0x71374491, 0xb5c0fbcf, 0xe9b5dba5, 0x3956c25b, 0x59f111f1, 0x923f82a4, 0xab1c5ed5,
	0xd807aa98, 0x12835b01, 0x243185be, 0x550c7dc3, 0x72be5d74, 0x80deb1fe, 0x9bdc06a7, 0xc19bf174,
	0xe49b69c1, 0xefbe4786, 0x0fc19dc6, 0x240ca1cc, 0x2de92c6f, 0x4a7484aa, 0x5cb0a9dc, 0x76f988da,
	0x983e5152, 0xa831c66d, 0xb00327c8, 0xbf597fc7, 0xc6e00bf3, 0xd5a79147, 0x06ca6351, 0x14292967,
	0x27b70a85, 0x2e1b2138, 0x4d2c6dfc, 0x53380d13, 0x650a7354, 0x766a0abb, 0x81c2c92e, 0x92722c85,
	0xa2bfe8a1, 0xa81a664b, 0xc24b8b70, 0xc76c51a3, 0xd192e819, 0xd6990624, 0xf40e3585, 0x106aa070,
	0x19a4c116, 0x1e376c08, 0x2748774c, 0x34b0bcb5, 0x391c0cb3, 0x4ed8aa4a, 0x5b9cca4f, 0x682e6ff3,
	0x748f82ee, 0x78a5636f, 0x84c87814, 0x8cc70208, 0x90befffa, 0xa4506ceb, 0xbef9a3f7, 0xc67178f2,
}

var sha256IV = Hash{
	0x6a09e667, 0xbb67ae85, 0x3c6ef372, 0xa54ff53a,
	0x510e527f, 0x9b05688c, 0x1f83d9ab, 0x5be0cd19,
}

// Reference: sha256Blocks processes padded 64-byte blocks from the IV.
// NOTE: the SHA-NI/ARMv8 asm stores the state words byte-swapped (little-
// endian view of the big-endian digest words); sha256Ref applies the swap.
// For a message <= 55 bytes: one padded block + one length block, and the
// final state (big-endian digest) must equal crypto/sha256 of the message.
func sha256Ref(msg []byte) Hash {
	sum := sha256.Sum256(msg)
	var h Hash
	for i := range h {
		h[i] = binary.LittleEndian.Uint32(sum[i*4 : i*4+4])
	}
	return h
}

func padMsg(msg []byte) []byte {
	// Build full padded block sequence: msg || 0x80 || zeros || 8-byte bitlen.
	n := len(msg)
	total := ((n + 9 + 63) / 64) * 64
	buf := make([]byte, total)
	copy(buf, msg)
	buf[n] = 0x80
	binary.BigEndian.PutUint64(buf[total-8:], uint64(n)*8)
	return buf
}

func TestSha256Blocks(t *testing.T) {
	rng := rand.New(rand.NewSource(4103))
	for i := 0; i < 32; i++ {
		n := rng.Intn(56) // fits in one padded block + length block
		msg := make([]byte, n)
		rng.Read(msg)
		p := padMsg(msg)
		h := sha256IV
		sha256Blocks(&h, p)
		want := sha256Ref(msg)
		if h != want {
			t.Fatalf("case %d (n=%d): got %x want %x", i, n, h, want)
		}
	}
	// Known vector: SHA-256 of "abc".
	h := sha256IV
	p := padMsg([]byte("abc"))
	sha256Blocks(&h, p)
	want := sha256Ref([]byte("abc"))
	if h != want {
		t.Fatalf("abc vector: got %x want %x", h, want)
	}
}

func BenchmarkSha256Blocks(b *testing.B) {
	p := make([]byte, 64*16)
	var h Hash
	h = sha256IV
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sha256Blocks(&h, p)
	}
}
