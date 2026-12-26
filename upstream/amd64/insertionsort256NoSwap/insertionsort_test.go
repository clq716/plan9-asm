package qsort

import (
	"math/rand"
	"sort"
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

func TestInsertionsort256NoSwap(t *testing.T) {
	mk := func(v uint64) u256 { return u256{0, 0, 0, v} }
	data := []u256{mk(9), mk(1), mk(2), mk(8), mk(3), mk(7)}
	insertionsort256NoSwap(data, 0, nil)
	for i, v := range []u256{mk(1), mk(2), mk(3), mk(7), mk(8), mk(9)} {
		if data[i] != v {
			t.Fatalf("fixed: data=%v", data)
		}
	}
	rng := rand.New(rand.NewSource(421))
	for iter := 0; iter < 100; iter++ {
		got := make([]u256, 2+rng.Intn(32))
		want := make([]u256, len(got))
		for i := range got {
			v := u256{rng.Uint64() >> 56, rng.Uint64() >> 56, rng.Uint64() >> 56, rng.Uint64() >> 56}
			got[i] = v
			want[i] = v
		}
		insertionsort256NoSwap(got, 0, nil)
		sort.Slice(want, func(i, j int) bool { return less256(want[i], want[j]) })
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("iter %d: data[%d]=%v want %v", iter, i, got[i], want[i])
			}
		}
	}
}

func BenchmarkInsertionsort256NoSwap(b *testing.B) {
	rng := rand.New(rand.NewSource(422))
	data := make([]u256, 128)
	for i := range data {
		data[i] = u256{rng.Uint64(), rng.Uint64(), rng.Uint64(), rng.Uint64()}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		insertionsort256NoSwap(data, 0, nil)
	}
}
