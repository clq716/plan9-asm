// Adapted from parquet-go/parquet-go/src/bloom/xxhash/sum64uint_test.go for the isolated assembly entry.
package xxhash

import (
	"encoding/binary"
	"math/rand"
	"testing"
	"testing/quick"
)

func TestMultiSum64Uint128(t *testing.T) {
	f := func(v [][16]byte) bool {
		h := make([]uint64, len(v))
		n := MultiSum64Uint128(h, v)
		if n != len(v) {
			t.Errorf("return value mismatch: got %d; want %d", n, len(v))
			return false
		}
		for i := range h {
			x := referenceSum64(v[i][:])
			if h[i] != x {
				t.Errorf("sum at index %d mismatch: got %064b; want %064b", i, h[i], x)
				return false
			}
		}
		return true
	}
	for _, n := range []int{0, 1, 7, 8, 15, 16, 17, 31, 32, 33, 255, 256, 257} {
		v := make([][16]byte, n)
		for j := range v {
			for k := range v[j] {
				v[j][k] = byte(j*17 + k)
			}
		}
		if !f(v) {
			t.Fatalf("length %d failed", n)
		}
	}
	if err := quick.Check(f, &quick.Config{Rand: rand.New(rand.NewSource(1))}); err != nil {
		t.Error(err)
	}
}

const benchmarkBufferSize = 4096

func BenchmarkMultiSum64Uint128(b *testing.B) {
	in := make([][16]byte, benchmarkBufferSize/16)
	for i := range in {
		binary.LittleEndian.PutUint64(in[i][:8], uint64(i))
		binary.LittleEndian.PutUint64(in[i][8:], uint64(i))
	}

	out := make([]uint64, len(in))
	b.SetBytes(benchmarkBufferSize)
	b.ReportAllocs()
	b.ResetTimer()
	for j := 0; j < b.N; j++ {
		MultiSum64Uint128(out, in)
	}
}
