package parquet

import (
	"math/rand"
	"testing"
)

type errno int

const (
	testOK               errno = 0
	testIndexOutOfBounds errno = 1
)

// big-endian unsigned compare of two 16-byte values
func beCmp(a, b *[16]byte) int {
	for i := 0; i < 16; i++ {
		if a[i] != b[i] {
			if a[i] < b[i] {
				return -1
			}
			return 1
		}
	}
	return 0
}

func refBE128Bounds(dict [][16]byte, indexes []int32) (*[16]byte, *[16]byte, errno) {
	if len(indexes) == 0 {
		return nil, nil, testOK
	}
	for _, idx := range indexes {
		if idx < 0 || int(idx) >= len(dict) {
			return nil, nil, testIndexOutOfBounds
		}
	}
	minV := &dict[indexes[0]]
	maxV := minV
	for _, idx := range indexes[1:] {
		v := &dict[idx]
		if beCmp(v, minV) < 0 {
			minV = v
		}
		if beCmp(v, maxV) > 0 {
			maxV = v
		}
	}
	return minV, maxV, testOK
}

func TestDictionaryBoundsBE128(t *testing.T) {
	rng := rand.New(rand.NewSource(342))
	for iter := 0; iter < 120; iter++ {
		dn := 1 + rng.Intn(32)
		in := 1 + rng.Intn(16)
		dict := make([][16]byte, dn)
		for i := range dict {
			rng.Read(dict[i][:])
		}
		indexes := make([]int32, in)
		for i := range indexes {
			indexes[i] = int32(rng.Intn(dn))
		}
		gotMin, gotMax, gotErr := dictionaryBoundsBE128(dict, indexes)
		wantMin, wantMax, wantErr := refBE128Bounds(dict, indexes)
		if gotErr != wantErr {
			t.Fatalf("iter %d: err=%d want %d", iter, gotErr, wantErr)
		}
		if gotErr == testOK {
			if gotMin == nil || gotMax == nil {
				t.Fatalf("iter %d: nil bounds", iter)
			}
			if gotMin != wantMin || gotMax != wantMax {
				t.Fatalf("iter %d: bounds pointers not into dict", iter)
			}
			for i := 0; i < 16; i++ {
				if gotMin[i] != wantMin[i] || gotMax[i] != wantMax[i] {
					t.Fatalf("iter %d: bounds content mismatch", iter)
				}
			}
		} else if gotMin != nil || gotMax != nil {
			t.Fatalf("iter %d: error with non-nil bounds", iter)
		}
	}
	// fixed vector: 16-byte big-endian numbers
	dict := make([][16]byte, 3)
	dict[0][15] = 5   // smallest
	dict[1][0] = 0xff // largest (high byte)
	dict[2][15] = 9   // middle
	min, max, err := dictionaryBoundsBE128(dict, []int32{0, 1, 2})
	if err != testOK || min != &dict[0] || max != &dict[1] {
		t.Fatalf("fixed: min=%v max=%v err=%d", min, max, err)
	}
	_, _, err = dictionaryBoundsBE128(dict, []int32{3})
	if err != testIndexOutOfBounds {
		t.Fatalf("oob: err=%d", err)
	}
	min, max, err = dictionaryBoundsBE128(dict, nil)
	if err != testOK || min != nil || max != nil {
		t.Fatalf("empty: min=%v max=%v err=%d", min, max, err)
	}
}

func BenchmarkDictionaryBoundsBE128(b *testing.B) {
	rng := rand.New(rand.NewSource(343))
	dict := make([][16]byte, 4096)
	indexes := make([]int32, 4096)
	for i := range dict {
		rng.Read(dict[i][:])
	}
	for i := range indexes {
		indexes[i] = int32(rng.Intn(4096))
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dictionaryBoundsBE128(dict, indexes)
	}
}
