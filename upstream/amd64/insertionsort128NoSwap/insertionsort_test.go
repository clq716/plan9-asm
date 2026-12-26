package qsort

import (
	"math/rand"
	"sort"
	"testing"
)

type u128 = struct {
	hi uint64
	lo uint64
}

func less128(a, b u128) bool {
	return a.hi < b.hi || (a.hi == b.hi && a.lo < b.lo)
}

// upstream sort16.go insertionsort128: insertion sort over the whole slice,
// hi-major unsigned comparison.
func TestInsertionsort128NoSwap(t *testing.T) {
	data := []u128{{0, 9}, {0, 1}, {0, 2}, {0, 8}, {0, 3}, {0, 7}}
	insertionsort128NoSwap(data, 0, nil)
	for i, v := range []u128{{0, 1}, {0, 2}, {0, 3}, {0, 7}, {0, 8}, {0, 9}} {
		if data[i] != v {
			t.Fatalf("fixed: data=%v", data)
		}
	}
	rng := rand.New(rand.NewSource(415))
	for iter := 0; iter < 100; iter++ {
		got := make([]u128, 2+rng.Intn(32))
		want := make([]u128, len(got))
		for i := range got {
			v := u128{rng.Uint64() >> 48, rng.Uint64() >> 48} // short keys keep values distinct
			got[i] = v
			want[i] = v
		}
		insertionsort128NoSwap(got, 0, nil)
		sort.Slice(want, func(i, j int) bool { return less128(want[i], want[j]) })
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("iter %d: data[%d]=%v want %v", iter, i, got[i], want[i])
			}
		}
	}
}

func BenchmarkInsertionsort128NoSwap(b *testing.B) {
	rng := rand.New(rand.NewSource(416))
	data := make([]u128, 256)
	for i := range data {
		data[i] = u128{rng.Uint64(), rng.Uint64()}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		insertionsort128NoSwap(data, 0, nil)
	}
}
