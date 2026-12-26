//go:build amd64

// Differential test of hChaChaAVX2 / hChaChaSSSE3 against the pure Go
// HChaCha20 (draft-irtf-cfrg-xchacha, ported below): 20 chacha rounds over
// constants|key|nonce, output = state words 0..3 and 12..15. The two kernels
// must also agree with each other.
package hardware

import (
	"encoding/binary"
	"math/bits"
	"math/rand"
	"testing"
)

// refHChaCha20 is the pure Go HChaCha20 (RFC draft-irtf-cfrg-xchacha):
// the state is constants | key | nonce, 8 chacha rounds (4 double rounds),
// and the output words are state[0..3] ++ state[12..15].
func refHChaCha20(out []byte, key, nonce []byte) {
	var x [16]uint32
	x[0], x[1], x[2], x[3] = 0x61707865, 0x3320646e, 0x79622d32, 0x6b206574
	for i := 0; i < 8; i++ {
		x[4+i] = binary.LittleEndian.Uint32(key[4*i:])
	}
	x[12] = binary.LittleEndian.Uint32(nonce[0:])
	x[13] = binary.LittleEndian.Uint32(nonce[4:])
	x[14] = binary.LittleEndian.Uint32(nonce[8:])
	x[15] = binary.LittleEndian.Uint32(nonce[12:])
	qr := func(a, b, c, d int) {
		x[a] += x[b]
		x[d] = bits.RotateLeft32(x[d]^x[a], 16)
		x[c] += x[d]
		x[b] = bits.RotateLeft32(x[b]^x[c], 12)
		x[a] += x[b]
		x[d] = bits.RotateLeft32(x[d]^x[a], 8)
		x[c] += x[d]
		x[b] = bits.RotateLeft32(x[b]^x[c], 7)
	}
	for i := 0; i < 10; i++ {
		qr(0, 4, 8, 12)
		qr(1, 5, 9, 13)
		qr(2, 6, 10, 14)
		qr(3, 7, 11, 15)
		qr(0, 5, 10, 15)
		qr(1, 6, 11, 12)
		qr(2, 7, 8, 13)
		qr(3, 4, 9, 14)
	}
	binary.LittleEndian.PutUint32(out[0:], x[0])
	binary.LittleEndian.PutUint32(out[4:], x[1])
	binary.LittleEndian.PutUint32(out[8:], x[2])
	binary.LittleEndian.PutUint32(out[12:], x[3])
	binary.LittleEndian.PutUint32(out[16:], x[12])
	binary.LittleEndian.PutUint32(out[20:], x[13])
	binary.LittleEndian.PutUint32(out[24:], x[14])
	binary.LittleEndian.PutUint32(out[28:], x[15])
}

func TestHChaCha(t *testing.T) {
	prng := rand.New(rand.NewSource(55))
	for iter := 0; iter < 8; iter++ {
		key := make([]byte, 32)
		nonce := make([]byte, 16)
		for i := range key {
			key[i] = byte(prng.Intn(256))
		}
		for i := range nonce {
			nonce[i] = byte(prng.Intn(256))
		}
		var want [32]byte
		refHChaCha20(want[:], key, nonce)
		var avx2, ssse3 [32]byte
		hChaChaAVX2(key, nonce, &avx2[0])
		hChaChaSSSE3(key, nonce, &ssse3[0])
		if avx2 != want {
			t.Fatalf("iter %d: AVX2 got %x, want %x", iter, avx2, want)
		}
		if ssse3 != want {
			t.Fatalf("iter %d: SSSE3 got %x, want %x", iter, ssse3, want)
		}
	}
}

func BenchmarkHChaChaAVX2(b *testing.B) {
	key := make([]byte, 32)
	nonce := make([]byte, 16)
	var out [32]byte
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hChaChaAVX2(key, nonce, &out[0])
	}
}

func BenchmarkHChaChaSSSE3(b *testing.B) {
	key := make([]byte, 32)
	nonce := make([]byte, 16)
	var out [32]byte
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hChaChaSSSE3(key, nonce, &out[0])
	}
}
