package parquet

import (
	"math/rand"
	"testing"

)

// provided for the asm AVX512 path switch (upstream: cpu.X86.HasAVX512VL)
var hasAVX512VL bool

type errno int

const (
	testOK               errno = 0
	testIndexOutOfBounds errno = 1
)

func refDictionaryBoundsInt64(dict []int64, indexes []int32) (min, max int64, err errno) {
	if len(indexes) == 0 {
		return 0, 0, testOK
	}
	for _, idx := range indexes {
		if idx < 0 || int(idx) >= len(dict) {
			return 0, 0, testIndexOutOfBounds
		}
	}
	min = dict[indexes[0]]
	max = min
	for _, idx := range indexes[1:] {
		v := dict[idx]
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}
	return min, max, testOK
}

func TestDictionaryBoundsInt64(t *testing.T) {
	rng := rand.New(rand.NewSource(340))
	for iter := 0; iter < 120; iter++ {
		dn := 1 + rng.Intn(64)
		in := 1 + rng.Intn(16)
		dict := make([]int64, dn)
		for i := range dict {
			dict[i] = rng.Int63() - 1<<62
		}
		indexes := make([]int32, in)
		for i := range indexes {
			indexes[i] = int32(rng.Intn(dn))
		}
		gotMin, gotMax, gotErr := dictionaryBoundsInt64(dict, indexes)
		wantMin, wantMax, wantErr := refDictionaryBoundsInt64(dict, indexes)
		if gotErr != wantErr {
			t.Fatalf("iter %d: err=%d want %d", iter, gotErr, wantErr)
		}
		if gotErr == testOK && (gotMin != wantMin || gotMax != wantMax) {
			t.Fatalf("iter %d: got (%v, %v) want (%v, %v)", iter, gotMin, gotMax, wantMin, wantMax)
		}
	}
	// fixed vector with known extremes (no reference needed)
	fixedDict := []int64{5, 3, 9, 1, 7}
	min, max, err := dictionaryBoundsInt64(fixedDict, []int32{0, 3, 2, 4})
	if err != testOK || min != 1 || max != 9 {
		t.Fatalf("fixed: min=%v max=%v err=%d", min, max, err)
	}
	// out-of-bounds index must report the error
	_, _, err = dictionaryBoundsInt64(fixedDict, []int32{0, 5})
	if err != testIndexOutOfBounds {
		t.Fatalf("oob: err=%d", err)
	}
	// empty indexes is ok and yields zero bounds
	min, max, err = dictionaryBoundsInt64(fixedDict, nil)
	if err != testOK || min != 0 || max != 0 {
		t.Fatalf("empty: min=%v max=%v err=%d", min, max, err)
	}
}

func BenchmarkDictionaryBoundsInt64(b *testing.B) {
	rng := rand.New(rand.NewSource(341))
	dict := make([]int64, 4096)
	indexes := make([]int32, 4096)
	for i := range dict {
		dict[i] = rng.Int63() - 1<<62
	}
	for i := range indexes {
		indexes[i] = int32(rng.Intn(4096))
	}
	b.SetBytes(8 * 4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dictionaryBoundsInt64(dict, indexes)
	}
}
