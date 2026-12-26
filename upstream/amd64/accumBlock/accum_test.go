package xxh3

import (
	"math/rand"
	"testing"
	"unsafe"
)

type u64 = uint64
type ptr = unsafe.Pointer

func TestAccumBlockVariants(t *testing.T) {
	rng := rand.New(rand.NewSource(600))
	for iter := 0; iter < 20; iter++ {
		var data [1024]byte
		var key [192]byte
		rng.Read(data[:])
		rng.Read(key[:192])
		// the asm uses the default key (first 192 bytes of xxh3 secret)
		// for differential we use custom key and scalar ref
		var accAVX2, accAVX512, accSSE [8]u64
		accumBlockAVX2(&accAVX2, unsafe.Pointer(&data[0]), unsafe.Pointer(&key[0]))
		accumBlockAVX512(&accAVX512, unsafe.Pointer(&data[0]), unsafe.Pointer(&key[0]))
		accumBlockSSE(&accSSE, unsafe.Pointer(&data[0]), unsafe.Pointer(&key[0]))
		// all SIMD variants must produce identical results
		for i := range accAVX2 {
			if accAVX2[i] != accAVX512[i] || accAVX2[i] != accSSE[i] {
				t.Fatalf("iter %d acc[%d]: AVX2=%x AVX512=%x SSE=%x", iter, i, accAVX2[i], accAVX512[i], accSSE[i])
			}
		}
	}
	// determinism
	var data [1024]byte
	var key [192]byte
	var a1, a2 [8]u64
	for i := range data {
		data[i] = byte(i)
	}
	for i := range key {
		key[i] = byte(i * 3)
	}
	accumBlockAVX2(&a1, unsafe.Pointer(&data[0]), unsafe.Pointer(&key[0]))
	accumBlockAVX2(&a2, unsafe.Pointer(&data[0]), unsafe.Pointer(&key[0]))
	for i := range a1 {
		if a1[i] != a2[i] {
			t.Fatalf("nondeterministic acc[%d]", i)
		}
	}
}

func BenchmarkAccumBlockAVX2(b *testing.B) {
	var acc [8]u64
	data := make([]byte, 1024)
	key := make([]byte, 192)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		accumBlockAVX2(&acc, unsafe.Pointer(&data[0]), unsafe.Pointer(&key[0]))
	}
}
