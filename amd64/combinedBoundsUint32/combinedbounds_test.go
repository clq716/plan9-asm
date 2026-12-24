package parquet

import (
	"math/rand"
	"testing"
)

// provided for the asm's AVX512 path switch; false selects the portable path
// (upstream page_bounds_amd64.go sets it from cpu.X86.HasAVX512VL)
var hasAVX512VL bool

func refBoundsUint32(data []uint32) (min, max uint32) {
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

func makeDataUint32(rng *rand.Rand, n int) []uint32 {
	data := make([]uint32, n)
	for i := range data {
		data[i] = rng.Uint32()
	}
	return data
}

func TestCombinedBoundsUint32(t *testing.T) {
	rng := rand.New(rand.NewSource(310))
	lens := []int{1, 2, 7, 8, 15, 16, 24, 31, 63, 64, 100, 256}
	for iter := 0; iter < 120; iter++ {
		n := lens[iter%len(lens)]
		data := makeDataUint32(rng, n)
		gotMin, gotMax := combinedBoundsUint32(data)
		wantMin, wantMax := refBoundsUint32(data)
		if gotMin != wantMin || gotMax != wantMax {
			t.Fatalf("iter %d n=%d: got (%v, %v) want (%v, %v)", iter, n, gotMin, gotMax, wantMin, wantMax)
		}
	}
	fixed := []uint32{0, 4294967295, 42}
	gotMin, gotMax := combinedBoundsUint32(fixed)
	wantMin, wantMax := refBoundsUint32(fixed)
	if gotMin != wantMin || gotMax != wantMax {
		t.Fatalf("fixed: got (%v, %v) want (%v, %v)", gotMin, gotMax, wantMin, wantMax)
	}
}

func BenchmarkCombinedBoundsUint32(b *testing.B) {
	rng := rand.New(rand.NewSource(311))
	data := makeDataUint32(rng, 4096)
	b.SetBytes(4 * 4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		combinedBoundsUint32(data)
	}
}
