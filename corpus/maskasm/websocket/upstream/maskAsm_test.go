package websocket

import (
	"math/bits"
	"math/rand"
	"testing"
)

// Reference: generic websocket mask loop - XOR with the mask key rotated one
// byte per position, returning the rotated key state.
func mirrorMask(p []byte, key uint32) uint32 {
	for i := range p {
		p[i] ^= byte(key)
		key = bits.RotateLeft32(key, 24)
	}
	return key
}

func TestMaskAsm(t *testing.T) {
	rng := rand.New(rand.NewSource(2837304))
	for i := 0; i < 64; i++ {
		n := 1 + rng.Intn(128)
		b := make([]byte, n)
		rng.Read(b)
		key := rng.Uint32()
		want := append([]byte{}, b...)
		wantKey := mirrorMask(want, key)
		gotKey := maskAsm(&b[0], n, key)
		for j := 0; j < n; j++ {
			if b[j] != want[j] {
				t.Fatalf("case %d byte %d: got %#x want %#x", i, j, b[j], want[j])
			}
		}
		if gotKey != wantKey {
			t.Fatalf("case %d: key state = %#x want %#x", i, gotKey, wantKey)
		}
	}
}

func BenchmarkMaskAsm(b *testing.B) {
	b1 := make([]byte, 4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		maskAsm(&b1[0], len(b1), uint32(i))
	}
}
