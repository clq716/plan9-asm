package bytestreamsplit

import (
	"encoding/binary"
	"math/rand"
	"testing"
)

// upstream bytestreamsplit_purego.go decodeFloat: byte-plane transposition.
// asm AVX2 path switch (upstream bytestreamsplit_simd_amd64.go)
var decodeFloatHasAVX2 bool

func refDecodeFloat(dst, src []byte) {
	n := len(src) / 4
	for i := 0; i < n; i++ {
		var v uint32
		for k := 0; k < 4; k++ {
			v |= uint32(src[k*n+i]) << (8 * k)
		}
		binary.LittleEndian.PutUint32(dst[4*i:], v)
	}
}

func TestDecodeFloat(t *testing.T) {
	rng := rand.New(rand.NewSource(331))
	for iter := 0; iter < 50; iter++ {
		n := 1 + rng.Intn(64)
		src := make([]byte, 4*n)
		rng.Read(src)
		dst := make([]byte, 4*n) // asm derives n from len(dst)
		decodeFloat(dst, src)
		want := make([]byte, 4*n)
		refDecodeFloat(want, src)
		for i := range want {
			if dst[i] != want[i] {
				t.Fatalf("iter %d byte %d: got %#x want %#x", iter, i, dst[i], want[i])
			}
		}
	}
	// fixed vector: two float32s 1.0 and 2.0, byte planes
	src := []byte{0, 0, 0, 0, 0, 0, 128, 63} // plane-wise garbage; build directly
	// value bytes LE: 1.0 = 00 00 80 3f, 2.0 = 00 00 00 40
	// planes: b0=[00,00] b1=[00,00] b2=[80,00] b3=[3f,40]
	src = []byte{0x00, 0x00, 0x00, 0x00, 0x80, 0x00, 0x3f, 0x40}
	dst := make([]byte, 8)
	decodeFloat(dst, src)
	want := []byte{0x00, 0x00, 0x80, 0x3f, 0x00, 0x00, 0x00, 0x40}
	for i := range want {
		if dst[i] != want[i] {
			t.Fatalf("fixed byte %d: %#x want %#x", i, dst[i], want[i])
		}
	}
}

func BenchmarkDecodeFloat(b *testing.B) {
	src := make([]byte, 4096)
	rng := rand.New(rand.NewSource(332))
	rng.Read(src)
	dst := make([]byte, 4096)
	b.SetBytes(4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		decodeFloat(dst, src)
	}
}
