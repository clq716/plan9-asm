package instr

import (
	"math"
	"testing"
)

// Add2 returns n+m computed with ADDQ, i.e. int64 wrap-around semantics.
func TestAdd2(t *testing.T) {
	cases := []struct {
		n, m, want int64
	}{
		{0, 0, 0},
		{1, 2, 3},
		{-5, 3, -2},
		{-1, -1, -2},
		{7, -7, 0},
		{1 << 40, 1 << 40, 1 << 41},
		{math.MaxInt64, 0, math.MaxInt64},
		{math.MinInt64, 0, math.MinInt64},
		{math.MaxInt64, 1, math.MinInt64}, // ADDQ wraps like Go's int64 +
		{math.MinInt64, -1, math.MaxInt64},
	}
	for _, c := range cases {
		if got := Add2(c.n, c.m); got != c.want {
			t.Errorf("Add2(%d, %d) = %d, want %d", c.n, c.m, got, c.want)
		}
	}
	// Differential against the Go + operator over a deterministic sweep.
	x := uint64(0x9e3779b97f4a7c15)
	for i := 0; i < 2000; i++ {
		x = x*6364136223846793005 + 1442695040888963407
		n := int64(x)
		x = x*6364136223846793005 + 1442695040888963407
		m := int64(x)
		if got, want := Add2(n, m), n+m; got != want {
			t.Fatalf("Add2(%d, %d) = %d, want %d", n, m, got, want)
		}
	}
}

var add2Sink int64

func BenchmarkAdd2(b *testing.B) {
	for i := 0; i < b.N; i++ {
		add2Sink = Add2(int64(i), 42)
	}
}
