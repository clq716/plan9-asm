package hexutil

import (
	"encoding/hex"
	"math/rand"
	"testing"
)

func TestEncodeBlocks(t *testing.T) {
	rng := rand.New(rand.NewSource(2837310))
	for i := 0; i < 32; i++ {
		n := 16 * (1 + rng.Intn(4))
		src := make([]byte, n)
		rng.Read(src)
		dst := make([]byte, n*2+16)
		encodeBlocks(&dst[0], &src[0], n/16)
		want := hex.EncodeToString(src)
		if string(dst[:n*2]) != want {
			t.Fatalf("case %d: got %q want %q", i, dst[:n*2], want)
		}
	}
}

func BenchmarkEncodeBlocks(b *testing.B) {
	src := make([]byte, 16*8)
	dst := make([]byte, 32*8)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		encodeBlocks(&dst[0], &src[0], 8)
	}
}
