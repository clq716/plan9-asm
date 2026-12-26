package parquet

import (
	"math"
	"testing"
)

func TestCombinedBoundsInt64AVX512(t *testing.T) {
	needAVX512VL(t)
	vectors := [][]int64{
		make([]int64, 32),
		make([]int64, 33),
		make([]int64, 63),
		make([]int64, 64),
		make([]int64, 65),
		make([]int64, 95),
		make([]int64, 96),
		make([]int64, 97),
		make([]int64, 127),
		make([]int64, 128),
		make([]int64, 129),
		make([]int64, 256),
		make([]int64, 1000),
		make([]int64, 4096),
	}
	for i := range vectors {
		for j := range vectors[i] {
			vectors[i][j] = int64((j*1103515245+i*12345)%2001) - 1000
		}
		switch i % 4 {
		case 0:
			vectors[i][0] = math.MinInt64
			vectors[i][len(vectors[i])-1] = math.MaxInt64
		case 1:
			for j := range vectors[i] {
				vectors[i][j] = -7
			}
		case 2:
			vectors[i][len(vectors[i])/2] = math.MinInt64
			vectors[i][len(vectors[i])/2+1] = math.MaxInt64
		}
	}
	// Upstream TestInt64PageBoundsAVX512VectorSlots: rotate both extrema through
	// every one of the 32 vector lanes in a second 32-wide iteration.
	for slot := 0; slot < 32; slot++ {
		v := make([]int64, 96)
		for i := range v {
			v[i] = int64(i) - 50
		}
		v[32+slot] = math.MinInt64
		v[32+(slot+1)%32] = math.MaxInt64
		vectors = append(vectors, v)
	}
	for i, data := range vectors {
		orig := append([]int64(nil), data...)
		min, max := combinedBoundsInt64AVX512(data)
		wantMin, wantMax := refBoundsInt64(orig)
		if min != wantMin || max != wantMax {
			t.Fatalf("vector %d len=%d: got (%d,%d) want (%d,%d)", i, len(data), min, max, wantMin, wantMax)
		}
		for j := range data {
			if data[j] != orig[j] {
				t.Fatalf("vector %d: input modified at %d", i, j)
			}
		}
		// repeated call must be stable
		min2, max2 := combinedBoundsInt64AVX512(data)
		if min2 != min || max2 != max {
			t.Fatalf("vector %d: second call (%d,%d) differs from (%d,%d)", i, min2, max2, min, max)
		}
	}
}

var sinkMin64, sinkMax64 int64

func BenchmarkCombinedBoundsInt64AVX512(b *testing.B) {
	data := make([]int64, 4096)
	for i := range data {
		data[i] = int64(i*2654435761) - 1<<31
	}
	b.SetBytes(int64(8 * len(data)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkMin64, sinkMax64 = combinedBoundsInt64AVX512(data)
	}
}
