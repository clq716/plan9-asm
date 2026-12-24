//go:build amd64

// Test of accumAVX2 / accumAVX512 / accumSSE (xxh3): all SIMD kernels must
// produce identical accumulator output for the same input.
package xxh3

import (
	"math/rand"
	"testing"
	"unsafe"
)

type u64 = uint64

func TestAccumCrossKernel(t *testing.T) {
	prng := rand.New(rand.NewSource(74))
	for _, length := range []u64{64, 128, 256, 1024} {
		data := make([]byte, length)
		key := make([]byte, length)
		for i := range data {
			data[i] = byte(prng.Intn(256))
			key[i] = byte(prng.Intn(256))
		}
		var acc1, acc2, acc3 [8]u64
		for i := range acc1 {
			acc1[i] = prng.Uint64()
			acc2[i] = acc1[i]
			acc3[i] = acc1[i]
		}
		accumAVX2(&acc1, unsafe.Pointer(&data[0]), unsafe.Pointer(&key[0]), length)
		accumAVX512(&acc2, unsafe.Pointer(&data[0]), unsafe.Pointer(&key[0]), length)
		accumSSE(&acc3, unsafe.Pointer(&data[0]), unsafe.Pointer(&key[0]), length)
		for i := range acc1 {
			if acc1[i] != acc2[i] || acc1[i] != acc3[i] {
				t.Fatalf("len=%d acc[%d]: AVX2=%d AVX512=%d SSE=%d", length, i, acc1[i], acc2[i], acc3[i])
			}
		}
	}
}

func BenchmarkAccumAVX2(b *testing.B) {
	data := make([]byte, 1024)
	key := make([]byte, 1024)
	var acc [8]u64
	b.SetBytes(1024)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		accumAVX2(&acc, unsafe.Pointer(&data[0]), unsafe.Pointer(&key[0]), 1024)
	}
}

func BenchmarkAccumAVX512(b *testing.B) {
	data := make([]byte, 1024)
	key := make([]byte, 1024)
	var acc [8]u64
	b.SetBytes(1024)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		accumAVX512(&acc, unsafe.Pointer(&data[0]), unsafe.Pointer(&key[0]), 1024)
	}
}

func BenchmarkAccumSSE(b *testing.B) {
	data := make([]byte, 1024)
	key := make([]byte, 1024)
	var acc [8]u64
	b.SetBytes(1024)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		accumSSE(&acc, unsafe.Pointer(&data[0]), unsafe.Pointer(&key[0]), 1024)
	}
}
