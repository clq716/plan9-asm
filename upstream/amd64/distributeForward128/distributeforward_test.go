package qsort

import (
	"math/rand"
	"testing"
)

type u128 = struct {
	hi uint64
	lo uint64
}

func less128(a, b u128) bool {
	return a.hi < b.hi || (a.hi == b.hi && a.lo < b.lo)
}

func refForward128(data, scratch []u128, limit, lo, hi int) (int, int) {
	pivot := data[0]
	count := 0
	last := lo - 1
	for i := lo; i <= hi; i++ {
		v := data[i]
		if less128(v, pivot) {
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

func TestDistributeForward128(t *testing.T) {
	data := []u128{{0, 5}, {0, 1}, {0, 9}, {0, 2}, {0, 8}}
	scratch := make([]u128, 8)
	ret := distributeForward128(data, scratch, 6, 1, 4)
	if ret != 2 || data[2] != (u128{0, 2}) || scratch[4] != (u128{0, 8}) || scratch[5] != (u128{0, 9}) {
		t.Fatalf("fixed: ret=%d data=%v scratch=%v", ret, data, scratch)
	}
	rng := rand.New(rand.NewSource(411))
	for iter := 0; iter < 200; iter++ {
		n := 2 + rng.Intn(48)
		got := make([]u128, n)
		want := make([]u128, n)
		for i := range got {
			v := u128{rng.Uint64(), rng.Uint64()}
			got[i] = v
			want[i] = v
		}
		scratch := make([]u128, 54)
		wantScratch := make([]u128, 54)
		limit := 1 + rng.Intn(50)
		ret := distributeForward128(got, scratch, limit, 1, n-1)
		refRet, count := refForward128(want, wantScratch, limit, 1, n-1)
		if ret != refRet {
			t.Fatalf("iter %d: ret=%d want %d", iter, ret, refRet)
		}
		for i := 0; i <= ret && i < n; i++ {
			if got[i] != want[i] {
				t.Fatalf("iter %d: data[%d]=%v want %v", iter, i, got[i], want[i])
			}
		}
		for i := 0; i < count; i++ {
			if scratch[limit-1-i] != wantScratch[limit-1-i] {
				t.Fatalf("iter %d: scratch mismatch at %d", iter, limit-1-i)
			}
		}
	}
}

func BenchmarkDistributeForward128(b *testing.B) {
	rng := rand.New(rand.NewSource(412))
	data := make([]u128, 2049)
	for i := range data {
		data[i] = u128{rng.Uint64(), rng.Uint64()}
	}
	scratch := make([]u128, 2048)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		distributeForward128(data, scratch, 1024, 1, 2048)
	}
}
