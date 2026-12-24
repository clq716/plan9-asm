package qsort

import (
	"math/rand"
	"testing"
)

type u256 = struct {
	a, b, c, d uint64
}

func less256(x, y u256) bool {
	if x.a != y.a {
		return x.a < y.a
	}
	if x.b != y.b {
		return x.b < y.b
	}
	if x.c != y.c {
		return x.c < y.c
	}
	return x.d < y.d
}

func refDistributeForward(data, scratch []u256, limit, lo, hi int) (int, int) {
	pivot := data[0]
	count := 0
	last := lo - 1
	for i := lo; i <= hi; i++ {
		v := data[i]
		if less256(v, pivot) {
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

func TestDistributeForward256(t *testing.T) {
	mk := func(v uint64) u256 { return u256{0, 0, 0, v} }
	data := []u256{mk(5), mk(1), mk(9), mk(2), mk(8)}
	scratch := make([]u256, 8)
	ret := distributeForward256(data, scratch, 6, 1, 4)
	if ret != 2 || data[2] != mk(2) || scratch[4] != mk(8) || scratch[5] != mk(9) {
		t.Fatalf("fixed: ret=%d data=%v scratch=%v", ret, data, scratch)
	}
	rng := rand.New(rand.NewSource(417))
	for iter := 0; iter < 200; iter++ {
		n := 2 + rng.Intn(32)
		got := make([]u256, n)
		want := make([]u256, n)
		for i := range got {
			v := u256{rng.Uint64() >> 56, rng.Uint64() >> 56, rng.Uint64() >> 56, rng.Uint64() >> 56}
			got[i] = v
			want[i] = v
		}
		scratch := make([]u256, 40)
		wantScratch := make([]u256, 40)
		limit := 1 + rng.Intn(36)
		ret := distributeForward256(got, scratch, limit, 1, n-1)
		refRet, count := refDistributeForward(want, wantScratch, limit, 1, n-1)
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

func BenchmarkDistributeForward256(b *testing.B) {
	rng := rand.New(rand.NewSource(419))
	data := make([]u256, 1025)
	for i := range data {
		data[i] = u256{rng.Uint64(), rng.Uint64(), rng.Uint64(), rng.Uint64()}
	}
	scratch := make([]u256, 1024)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		distributeForward256(data, scratch, 1024, 1, 1024)
	}
}
