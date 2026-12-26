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

func refDictionaryBoundsUint32(dict []uint32, indexes []int32) (min, max uint32, err errno) {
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

func TestDictionaryBoundsUint32(t *testing.T) {
	rng := rand.New(rand.NewSource(340))
	for iter := 0; iter < 120; iter++ {
		dn := 1 + rng.Intn(64)
		in := 1 + rng.Intn(16)
		dict := make([]uint32, dn)
		for i := range dict {
			dict[i] = rng.Uint32()
		}
		indexes := make([]int32, in)
		for i := range indexes {
			indexes[i] = int32(rng.Intn(dn))
		}
		gotMin, gotMax, gotErr := dictionaryBoundsUint32(dict, indexes)
		wantMin, wantMax, wantErr := refDictionaryBoundsUint32(dict, indexes)
		if gotErr != wantErr {
			t.Fatalf("iter %d: err=%d want %d", iter, gotErr, wantErr)
		}
		if gotErr == testOK && (gotMin != wantMin || gotMax != wantMax) {
			t.Fatalf("iter %d: got (%v, %v) want (%v, %v)", iter, gotMin, gotMax, wantMin, wantMax)
		}
	}
	// fixed vector with known extremes (no reference needed)
	fixedDict := []uint32{5, 3, 9, 1, 7}
	min, max, err := dictionaryBoundsUint32(fixedDict, []int32{0, 3, 2, 4})
	if err != testOK || min != 1 || max != 9 {
		t.Fatalf("fixed: min=%v max=%v err=%d", min, max, err)
	}
	// out-of-bounds index must report the error
	_, _, err = dictionaryBoundsUint32(fixedDict, []int32{0, 5})
	if err != testIndexOutOfBounds {
		t.Fatalf("oob: err=%d", err)
	}
	// empty indexes is ok and yields zero bounds
	min, max, err = dictionaryBoundsUint32(fixedDict, nil)
	if err != testOK || min != 0 || max != 0 {
		t.Fatalf("empty: min=%v max=%v err=%d", min, max, err)
	}
}

func BenchmarkDictionaryBoundsUint32(b *testing.B) {
	rng := rand.New(rand.NewSource(341))
	dict := make([]uint32, 4096)
	indexes := make([]int32, 4096)
	for i := range dict {
		dict[i] = rng.Uint32()
	}
	for i := range indexes {
		indexes[i] = int32(rng.Intn(4096))
	}
	b.SetBytes(4 * 4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dictionaryBoundsUint32(dict, indexes)
	}
}
