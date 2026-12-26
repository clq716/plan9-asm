package bytealg

import (
	"math/rand"
	"testing"
)

func refBroadcast(dst []byte, src byte) {
	for i := range dst {
		dst[i] = src
	}
}

func TestBroadcastAVX2(t *testing.T) {
	rng := rand.New(rand.NewSource(301))
	for _, n := range []int{1, 7, 8, 15, 16, 31, 32, 64, 100, 4096} {
		dst := make([]byte, n+16)
		for i := range dst {
			dst[i] = 0xA5
		}
		src := byte(rng.Intn(256))
		broadcastAVX2(dst[:n], src)
		for i := 0; i < n; i++ {
			if dst[i] != src {
				t.Fatalf("len=%d byte %d: got %#x want %#x", n, i, dst[i], src)
			}
		}
		for i := n; i < len(dst); i++ {
			if dst[i] != 0xA5 {
				t.Fatalf("len=%d: overwrote byte %d: %#x", n, i, dst[i])
			}
		}
	}
	dst := make([]byte, 24)
	broadcastAVX2(dst, 0x5b)
	for i := range dst {
		if dst[i] != 0x5b {
			t.Fatalf("fixed byte %d: %#x", i, dst[i])
		}
	}
}

func BenchmarkBroadcastAVX2(b *testing.B) {
	dst := make([]byte, 4096)
	b.SetBytes(4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		broadcastAVX2(dst, 0xab)
	}
}
