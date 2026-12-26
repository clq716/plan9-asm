package parquet

import (
	"math/rand"
	"testing"
)

// provided for the asm's AVX512 path switch; false selects the portable path
// (upstream page_bounds_amd64.go sets it from cpu.X86.HasAVX512VL)
var hasAVX512VL bool

func refBoundsFloat64(data []float64) (min, max float64) {
	for i, v := range data {
		if i == 0 || v < min {
			min = v
		}
		if i == 0 || v > max {
			max = v
		}
	}
	return min, max
}

func makeDataFloat64(rng *rand.Rand, n int) []float64 {
	data := make([]float64, n)
	for i := range data {
		data[i] = rng.Float64()*8 - 4
	}
	return data
}

func TestCombinedBoundsFloat64(t *testing.T) {
	rng := rand.New(rand.NewSource(310))
	lens := []int{1, 2, 7, 8, 15, 16, 24, 31, 63, 64, 100, 256}
	for iter := 0; iter < 120; iter++ {
		n := lens[iter%len(lens)]
		data := makeDataFloat64(rng, n)
		gotMin, gotMax := combinedBoundsFloat64(data)
		wantMin, wantMax := refBoundsFloat64(data)
		if gotMin != wantMin || gotMax != wantMax {
			t.Fatalf("iter %d n=%d: got (%v, %v) want (%v, %v)", iter, n, gotMin, gotMax, wantMin, wantMax)
		}
	}
	fixed := []float64{1.5, -2.5, 0, 3.25}
	gotMin, gotMax := combinedBoundsFloat64(fixed)
	wantMin, wantMax := refBoundsFloat64(fixed)
	if gotMin != wantMin || gotMax != wantMax {
		t.Fatalf("fixed: got (%v, %v) want (%v, %v)", gotMin, gotMax, wantMin, wantMax)
	}
}

func BenchmarkCombinedBoundsFloat64(b *testing.B) {
	rng := rand.New(rand.NewSource(311))
	data := makeDataFloat64(rng, 4096)
	b.SetBytes(8 * 4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		combinedBoundsFloat64(data)
	}
}
