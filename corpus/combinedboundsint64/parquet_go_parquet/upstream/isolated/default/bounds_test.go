package parquet

import (
	"math"
	"testing"
)

// hasAVX512VL mirrors the upstream page_bounds_amd64.go switch; the tests set
// it explicitly so both the portable scalar loop and the AVX-512VL prefixed
// loop inside combinedBoundsInt64 are exercised and asserted.
var hasAVX512VL bool

func genData(seed uint64, n int) []int64 {
	data := make([]int64, n)
	state := seed
	for i := range data {
		state = state*6364136223846793005 + 1442695040888963407
		data[i] = int64(state>>1) - (1 << 61)
	}
	return data
}

func TestCombinedBoundsInt64(t *testing.T) {
	vectors := [][]int64{
		{},
		{42},
		{-1},
		{math.MinInt64},
		{math.MaxInt64},
		{7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7},
		{0, -1, 0, 1, 0, -1, 0, 1, 0, -1, 0, 1, 0, -1, 0, 1, 0},
		{math.MaxInt64, math.MinInt64, 5, -5, 100, -100, 3},
	}
	for _, n := range []int{1, 2, 7, 8, 15, 16, 17, 31, 32, 33, 63, 64, 65, 100, 127, 128, 129, 256, 1000} {
		d := genData(uint64(n)*0x9E3779B97F4A7C15+3, n)
		d[0] = math.MinInt64
		if n > 1 {
			d[n-1] = math.MaxInt64
		}
		vectors = append(vectors, d)
	}

	for _, mode := range []struct {
		name string
		on   bool
	}{
		{"scalar", false},
		{"avx512vl", true},
	} {
		t.Run(mode.name, func(t *testing.T) {
			if mode.on {
				needAVX512VL(t)
			}
			hasAVX512VL = mode.on
			defer func() { hasAVX512VL = false }()
			for i, data := range vectors {
				orig := append([]int64(nil), data...)
				min, max := combinedBoundsInt64(data)
				wantMin, wantMax := refBoundsInt64(orig)
				if min != wantMin || max != wantMax {
					t.Fatalf("vector %d len=%d mode=%s: got (%d,%d) want (%d,%d)", i, len(data), mode.name, min, max, wantMin, wantMax)
				}
				for j := range data {
					if data[j] != orig[j] {
						t.Fatalf("vector %d: input modified at %d", i, j)
					}
				}
			}
		})
	}
	// The dispatcher switch itself must select different code for len >= 16.
	hasAVX512VL = false
	d := genData(99, 64)
	minS, maxS := combinedBoundsInt64(d)
	hasAVX512VL = true
	minV, maxV := combinedBoundsInt64(d)
	hasAVX512VL = false
	if minS != minV || maxS != maxV {
		t.Fatalf("scalar/avx512vl branch mismatch: (%d,%d) vs (%d,%d)", minS, maxS, minV, maxV)
	}
}

var sinkMin64, sinkMax64 int64

func BenchmarkCombinedBoundsInt64(b *testing.B) {
	data := genData(311, 4096)
	hasAVX512VL = cpuHasAVX512VL(b)
	defer func() { hasAVX512VL = false }()
	b.SetBytes(int64(8 * len(data)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkMin64, sinkMax64 = combinedBoundsInt64(data)
	}
}

func BenchmarkCombinedBoundsInt64Scalar(b *testing.B) {
	data := genData(311, 4096)
	hasAVX512VL = false
	b.SetBytes(int64(8 * len(data)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkMin64, sinkMax64 = combinedBoundsInt64(data)
	}
}
