// Adapted from parquet-go/parquet-go/src/bloom/xxhash/sum64uint_test.go for the isolated assembly entry.
package xxhash

import (
	"encoding/binary"
	"math/rand"
	"testing"
	"testing/quick"
)

func TestMultiSum64Uint16(t *testing.T) {
	f := func(v []uint16) bool {
		h := make([]uint64, len(v))
		n := MultiSum64Uint16(h, v)
		if n != len(v) {
			t.Errorf("return value mismatch: got %d; want %d", n, len(v))
			return false
		}
		for i := range h {
			b := [2]byte{}
			binary.LittleEndian.PutUint16(b[:], v[i])
			x := referenceSum64(b[:])
			if h[i] != x {
				t.Errorf("sum at index %d mismatch: got %064b; want %064b", i, h[i], x)
				return false
			}
		}
		return true
	}
	for _, n := range []int{0, 1, 7, 8, 15, 16, 17, 31, 32, 33, 255, 256, 257} {
		v := make([]uint16, n)
		for j := range v {
			v[j] = uint16(j*17 + 1)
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

func BenchmarkMultiSum64Uint16(b *testing.B) {
	in := make([]uint16, benchmarkBufferSize/2)
	for i := range in {
		in[i] = uint16(i)
	}

	out := make([]uint64, len(in))
	b.SetBytes(benchmarkBufferSize)
	b.ReportAllocs()
	b.ResetTimer()
	for j := 0; j < b.N; j++ {
		MultiSum64Uint16(out, in)
	}
}
