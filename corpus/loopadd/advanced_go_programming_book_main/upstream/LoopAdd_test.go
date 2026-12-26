package main

import (
	"math/rand"
	"testing"
)

// LoopAdd returns sum_{i=0}^{cnt-1} (v0 + i*step) with int64 wrap-around.
func TestLoopAdd(t *testing.T) {
	rng := rand.New(rand.NewSource(2837217))
	for i := 0; i < 64; i++ {
		cnt := rng.Intn(100)
		v0 := int(rng.Int63n(1000))
		step := int(rng.Int63n(10))
		var want int
		vi := v0
		for j := 0; j < cnt; j++ {
			want += vi
			vi += step
		}
		if got := LoopAdd(cnt, v0, step); got != want {
			t.Fatalf("case %d: got %d want %d", i, got, want)
		}
	}
	if got := LoopAdd(0, 5, 3); got != 0 {
		t.Fatalf("cnt=0: got %d want 0", got)
	}
}

func BenchmarkLoopAdd(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		LoopAdd(100, 1, 2)
	}
}
