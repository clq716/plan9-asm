package slice

import (
	"math/rand"
	"testing"
)

// AsmSumInt16Slice adds int16 elements with int16 wrap-around.
func TestAsmSumInt16Slice(t *testing.T) {
	rng := rand.New(rand.NewSource(2837214))
	for i := 0; i < 64; i++ {
		v := make([]int16, rng.Intn(64))
		for j := range v {
			v[j] = int16(rng.Intn(65536) - 32768)
		}
		var want int16
		for _, x := range v {
			want += x
		}
		if got := AsmSumInt16Slice(v); got != want {
			t.Fatalf("case %d: got %d want %d", i, got, want)
		}
	}
	// empty slice
	if got := AsmSumInt16Slice(nil); got != 0 {
		t.Fatalf("nil slice: got %d want 0", got)
	}
}

func BenchmarkAsmSumInt16Slice(b *testing.B) {
	v := make([]int16, 1024)
	rng := rand.New(rand.NewSource(1))
	for j := range v {
		v[j] = int16(rng.Intn(65536) - 32768)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		AsmSumInt16Slice(v)
	}
}
