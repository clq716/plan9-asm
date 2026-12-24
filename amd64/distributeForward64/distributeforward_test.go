package qsort

import (
	"math/rand"
	"testing"
)

// scalar port of the assembly contract: pivot=data[0]; elements < pivot are
// shifted left by the number of distributed elements seen so far, elements
// >= pivot are written to scratch[limit-1-count] in encounter order; the loop
// stops after writing the limit-th element; ret = lastExamined - count.
func refForward64(data, scratch []uint64, limit, lo, hi int) (int, int) {
	pivot := data[0]
	count := 0
	last := lo - 1
	for i := lo; i <= hi; i++ {
		v := data[i]
		if v < pivot {
			data[i-count] = v
		} else {
			scratch[limit-1-count] = v
			count++
		}
		last = i
		if count == limit {
			break
		}
	}
	return last - count, count
}

func TestDistributeForward64(t *testing.T) {
	// fixed vector from the calibration run: data=[5 1 9 2 8] -> ret=2,
	// data=[5 1 2 2 8] (tail stale), scratch[4]=8 scratch[5]=9
	data := []uint64{5, 1, 9, 2, 8}
	scratch := make([]uint64, 8)
	ret := distributeForward64(data, scratch, 6, 1, 4)
	if ret != 2 || data[0] != 5 || data[1] != 1 || data[2] != 2 || scratch[4] != 8 || scratch[5] != 9 {
		t.Fatalf("fixed: ret=%d data=%v scratch=%v", ret, data, scratch)
	}
	// early stop at limit=1: data=[5 9 1 8 2] -> ret=0, scratch[0]=9
	data2 := []uint64{5, 9, 1, 8, 2}
	scratch2 := make([]uint64, 8)
	ret2 := distributeForward64(data2, scratch2, 1, 1, 4)
	if ret2 != 0 || scratch2[0] != 9 {
		t.Fatalf("limit1: ret=%d data=%v scratch=%v", ret2, data2, scratch2)
	}
	// differential against the scalar port
	rng := rand.New(rand.NewSource(401))
	for iter := 0; iter < 200; iter++ {
		n := 2 + rng.Intn(64)
		got := make([]uint64, n)
		want := make([]uint64, n)
		for i := range got {
			v := rng.Uint64()
			got[i] = v
			want[i] = v
		}
		scratch := make([]uint64, 70)
		wantScratch := make([]uint64, 70)
		limit := 1 + rng.Intn(66)
		lo := 1
		ret := distributeForward64(got, scratch, limit, lo, n-1)
		refRet, count := refForward64(want, wantScratch, limit, lo, n-1)
		if ret != refRet {
			t.Fatalf("iter %d: ret=%d want %d", iter, ret, refRet)
		}
		for i := 0; i <= ret && i < n; i++ {
			if got[i] != want[i] {
				t.Fatalf("iter %d: data[%d]=%d want %d", iter, i, got[i], want[i])
			}
		}
		for i := 0; i < count; i++ {
			if scratch[limit-1-i] != wantScratch[limit-1-i] {
				t.Fatalf("iter %d: scratch[%d]=%d want %d", iter, limit-1-i, scratch[limit-1-i], wantScratch[limit-1-i])
			}
		}
	}
}

func BenchmarkDistributeForward64(b *testing.B) {
	data := make([]uint64, 4097)
	rng := rand.New(rand.NewSource(402))
	for i := range data {
		data[i] = rng.Uint64()
	}
	scratch := make([]uint64, 4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		distributeForward64(data, scratch, 1024, 1, 4096)
	}
}
