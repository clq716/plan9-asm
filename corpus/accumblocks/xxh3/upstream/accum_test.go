package xxh3

import (
	"math/rand"
	"testing"
	"unsafe"
)

type u64 = uint64
type ptr = unsafe.Pointer

func TestAccumBlocksVariants(t *testing.T) {
	rng := rand.New(rand.NewSource(601))
	for iter := 0; iter < 20; iter++ {
		blocks := 1 + u64(rng.Intn(4))
		data := make([]byte, 1024*blocks)
		key := make([]byte, 192)
		rng.Read(data)
		rng.Read(key[:])
		var accAVX2, accAVX512, accSSE [8]u64
		accumBlocksAVX2(&accAVX2, unsafe.Pointer(&data[0]), unsafe.Pointer(&key[0]), blocks)
		accumBlocksAVX512(&accAVX512, unsafe.Pointer(&data[0]), unsafe.Pointer(&key[0]), blocks)
		accumBlocksSSE(&accSSE, unsafe.Pointer(&data[0]), unsafe.Pointer(&key[0]), blocks)
		for i := range accAVX2 {
			if accAVX2[i] != accAVX512[i] || accAVX2[i] != accSSE[i] {
				t.Fatalf("iter %d blocks=%d acc[%d]: AVX2=%x AVX512=%x SSE=%x", iter, blocks, i, accAVX2[i], accAVX512[i], accSSE[i])
			}
		}
	}
	// block count consistency: 2 blocks ≠ 1 block
	var data [2048]byte
	var key [192]byte
	for i := range data {
		data[i] = byte(i)
	}
	var a1, a2 [8]u64
	accumBlocksAVX2(&a1, unsafe.Pointer(&data[0]), unsafe.Pointer(&key[0]), 2)
	accumBlocksAVX2(&a2, unsafe.Pointer(&data[0]), unsafe.Pointer(&key[0]), 1)
	same := true
	for i := range a1 {
		if a1[i] != a2[i] {
			same = false
		}
	}
	if same {
		t.Fatal("2 blocks produced same result as 1 block")
	}
}

func BenchmarkAccumBlocksAVX2(b *testing.B) {
	var acc [8]u64
	data := make([]byte, 4096)
	key := make([]byte, 192)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		accumBlocksAVX2(&acc, unsafe.Pointer(&data[0]), unsafe.Pointer(&key[0]), 4)
	}
}
