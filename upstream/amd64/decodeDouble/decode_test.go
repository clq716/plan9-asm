package bytestreamsplit

import (
	"encoding/binary"
	"math/rand"
	"testing"
)

// upstream bytestreamsplit_purego.go decodeDouble: byte-plane transposition.
// asm AVX512 path switch (upstream bytestreamsplit_simd_amd64.go)
var decodeDoubleHasAVX512 bool

func refDecodeDouble(dst, src []byte) {
	n := len(src) / 8
	for i := 0; i < n; i++ {
		var v uint64
		for k := 0; k < 8; k++ {
			v |= uint64(src[k*n+i]) << (8 * k)
		}
		binary.LittleEndian.PutUint64(dst[8*i:], v)
	}
}

func TestDecodeDouble(t *testing.T) {
	rng := rand.New(rand.NewSource(333))
	for iter := 0; iter < 50; iter++ {
		n := 1 + rng.Intn(64)
		src := make([]byte, 8*n)
		rng.Read(src)
		dst := make([]byte, 8*n) // asm derives n from len(dst)
		decodeDouble(dst, src)
		want := make([]byte, 8*n)
		refDecodeDouble(want, src)
		for i := range want {
			if dst[i] != want[i] {
				t.Fatalf("iter %d byte %d: got %#x want %#x", iter, i, dst[i], want[i])
			}
		}
	}
	// fixed vector: doubles 1.0 = LE 00..80? 1.0 = 0x3FF0000000000000
	// planes b0..b7 with two values: 1.0 (00 00 00 00 00 00 f0 3f), 2.0 (00..00 40)
	src := []byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0xf0, 0x3f, 0, 0, 0, 0, 0, 0, 0, 0x40}
	// src layout: plane k at src[k*n : (k+1)*n], n=2:
	// value1 bytes: 00 00 00 00 00 00 f0 3f ; value2: 00 00 00 00 00 00 00 40
	// plane0: [00,00] plane1: [00,00] plane2..5: [00,00] plane6: [f0,00] plane7: [3f,40]
	src = make([]byte, 16)
	src[12] = 0xf0 // plane6[0]
	src[14] = 0x3f // plane7[0]
	src[15] = 0x40 // plane7[1]
	dst := make([]byte, 16)
	decodeDouble(dst, src)
	want := []byte{0, 0, 0, 0, 0, 0, 0xf0, 0x3f, 0, 0, 0, 0, 0, 0, 0, 0x40}
	for i := range want {
		if dst[i] != want[i] {
			t.Fatalf("fixed byte %d: %#x want %#x", i, dst[i], want[i])
		}
	}
}

func BenchmarkDecodeDouble(b *testing.B) {
	src := make([]byte, 4096)
	rng := rand.New(rand.NewSource(334))
	rng.Read(src)
	dst := make([]byte, 4096)
	b.SetBytes(4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		decodeDouble(dst, src)
	}
}
