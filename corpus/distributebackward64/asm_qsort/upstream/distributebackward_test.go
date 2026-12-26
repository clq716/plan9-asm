package qsort

import (
	"math/rand"
	"testing"
)

// scalar port of the backward contract: pivot=data[0]; scanning hi down to
// lo+1 (lo excluded), elements < pivot go to scratch[count] ascending,
// elements >= pivot are shifted right by count-so-far; ret = indexAfterLast
// + count.
func refBackward64(data, scratch []uint64, limit, lo, hi int) (int, int) {
	pivot := data[0]
	count := 0
	i := hi
	for ; i > lo; i-- {
		v := data[i]
		if v < pivot {
			scratch[count] = v
			count++
		} else {
			data[i+count] = v
		}
		if count == limit {
			i--
			break
		}
	}
	return i + count, count
}

func TestDistributeBackward64(t *testing.T) {
	// calibration vector: data=[5 1 9 2 8] -> ret=2, data[3]=9, scratch[0]=2
	data := []uint64{5, 1, 9, 2, 8}
	scratch := make([]uint64, 8)
	ret := distributeBackward64(data, scratch, 6, 1, 4)
	if ret != 2 || data[3] != 9 || scratch[0] != 2 {
		t.Fatalf("fixed: ret=%d data=%v scratch=%v", ret, data, scratch)
	}
	// limit=1: ret=3, scratch[0]=2
	data2 := []uint64{5, 1, 9, 2, 8}
	scratch2 := make([]uint64, 8)
	ret2 := distributeBackward64(data2, scratch2, 1, 1, 4)
	if ret2 != 3 || scratch2[0] != 2 {
		t.Fatalf("limit1: ret=%d data=%v scratch=%v", ret2, data2, scratch2)
	}
	rng := rand.New(rand.NewSource(403))
	for iter := 0; iter < 200; iter++ {
		n := 2 + rng.Intn(64)
		limit := 1 + rng.Intn(66)
		got := make([]uint64, n+limit+8)
		want := make([]uint64, n+limit+8)
		for i := range got {
			v := rng.Uint64()
			got[i] = v
			want[i] = v
		}
		scratch := make([]uint64, 70)
		wantScratch := make([]uint64, 70)
		lo := 1
		ret := distributeBackward64(got, scratch, limit, lo, n-1)
		refRet, count := refBackward64(want, wantScratch, limit, lo, n-1)
		if ret != refRet {
			t.Fatalf("iter %d: ret=%d want %d", iter, ret, refRet)
		}
		// compacted >= region [lo+count .. n-1+count) matches
		for i := lo + count; i < n-1+count; i++ {
			if got[i] != want[i] {
				t.Fatalf("iter %d: data[%d]=%d want %d", iter, i, got[i], want[i])
			}
		}
		for i := 0; i < count; i++ {
			if scratch[i] != wantScratch[i] {
				t.Fatalf("iter %d: scratch[%d]=%d want %d", iter, i, scratch[i], wantScratch[i])
			}
		}
	}
}

func BenchmarkDistributeBackward64(b *testing.B) {
	data := make([]uint64, 4097)
	rng := rand.New(rand.NewSource(404))
	for i := range data {
		data[i] = rng.Uint64()
	}
	scratch := make([]uint64, 4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		distributeBackward64(data, scratch, 1024, 1, 4096)
	}
}
