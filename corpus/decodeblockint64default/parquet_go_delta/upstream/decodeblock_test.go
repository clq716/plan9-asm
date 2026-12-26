package delta

import (
	"math/rand"
	"testing"
)

// upstream binary_packed_purego.go decodeBlockInt64: in-place prefix sum.
func refDecodeBlockInt64(dst []int64, minDelta, lastValue int64) int64 {
	for i := range dst {
		dst[i] += minDelta
		dst[i] += lastValue
		lastValue = dst[i]
	}
	return lastValue
}

func TestDecodeBlockInt64Default(t *testing.T) {
	rng := rand.New(rand.NewSource(320))
	for iter := 0; iter < 100; iter++ {
		n := 1 + rng.Intn(64)
		dst := make([]int64, n)
		for i := range dst {
			dst[i] = rng.Int63n(1 << 20)
		}
		want := append([]int64(nil), dst...)
		minDelta := rng.Int63n(1000) - 500
		lastValue := rng.Int63()
		got := decodeBlockInt64Default(dst, minDelta, lastValue)
		ref := refDecodeBlockInt64(want, minDelta, lastValue)
		if got != ref {
			t.Fatalf("iter %d: got %d want %d", iter, got, ref)
		}
		for i := range dst {
			if dst[i] != want[i] {
				t.Fatalf("iter %d word %d: got %d want %d", iter, i, dst[i], want[i])
			}
		}
	}
	// fixed vector: deltas 1,2,3 minDelta=10 lastValue=100 -> 111,123,136
	dst := []int64{1, 2, 3}
	got := decodeBlockInt64Default(dst, 10, 100)
	if got != 136 || dst[0] != 111 || dst[1] != 123 || dst[2] != 136 {
		t.Fatalf("fixed: got=%d dst=%v", got, dst)
	}
}

func BenchmarkDecodeBlockInt64Default(b *testing.B) {
	dst := make([]int64, 1024)
	for i := range dst {
		dst[i] = int64(i)
	}
	b.SetBytes(8 * 1024)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		decodeBlockInt64Default(dst, 7, 1<<40)
	}
}
