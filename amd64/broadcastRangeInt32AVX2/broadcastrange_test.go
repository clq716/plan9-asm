package parquet

import (
	"math/rand"
	"testing"
)

// range table consumed by the asm: [0..7] at +0, the value 8 at +32
// (upstream column_buffer_amd64.s expects this symbol from the package).
var range0n8 = [9]int32{0, 1, 2, 3, 4, 5, 6, 7, 8}

func TestBroadcastRangeInt32AVX2(t *testing.T) {
	rng := rand.New(rand.NewSource(302))
	for _, n := range []int{1, 7, 8, 15, 16, 31, 32, 64, 100} {
		dst := make([]int32, n+8)
		for i := range dst {
			dst[i] = -1
		}
		base := int32(rng.Int31() - 1<<30)
		broadcastRangeInt32AVX2(dst[:n], base)
		for i := 0; i < n; i++ {
			if dst[i] != base+int32(i) {
				t.Fatalf("len=%d i=%d: got %d want %d", n, i, dst[i], base+int32(i))
			}
		}
		for i := n; i < len(dst); i++ {
			if dst[i] != -1 {
				t.Fatalf("len=%d: overwrote i=%d", n, i)
			}
		}
	}
	dst := make([]int32, 8)
	broadcastRangeInt32AVX2(dst, 1000)
	for i, v := range dst {
		if v != int32(1000+i) {
			t.Fatalf("fixed i=%d: %d", i, v)
		}
	}
}

func BenchmarkBroadcastRangeInt32AVX2(b *testing.B) {
	dst := make([]int32, 4096)
	b.SetBytes(4 * 4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		broadcastRangeInt32AVX2(dst, 1<<30)
	}
}
