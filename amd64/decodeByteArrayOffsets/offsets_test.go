package delta

import (
	"math/rand"
	"testing"
)

// upstream: offsets[i] = running sum of prefix[i]+suffix[i] before value i,
// plus the final total at offsets[len(suffix)].
func refDecodeByteArrayOffsets(offsets []uint32, prefix, suffix []int32) {
	var total uint32
	for i := range suffix {
		offsets[i] = total
		total += uint32(prefix[i]) + uint32(suffix[i])
	}
	offsets[len(suffix)] = total
}

func TestDecodeByteArrayOffsets(t *testing.T) {
	rng := rand.New(rand.NewSource(321))
	for iter := 0; iter < 100; iter++ {
		n := 1 + rng.Intn(32)
		prefix := make([]int32, n)
		suffix := make([]int32, n)
		for i := range suffix {
			prefix[i] = int32(rng.Intn(16))
			suffix[i] = int32(rng.Intn(16))
		}
		offsets := make([]uint32, n+1)
		decodeByteArrayOffsets(offsets, prefix, suffix)
		want := make([]uint32, n+1)
		refDecodeByteArrayOffsets(want, prefix, suffix)
		for i := range offsets {
			if offsets[i] != want[i] {
				t.Fatalf("iter %d offsets[%d] = %d want %d", iter, i, offsets[i], want[i])
			}
		}
	}
	// fixed vector: prefix 2,1 / suffix 3,4 -> 0,5,10
	offsets := make([]uint32, 3)
	decodeByteArrayOffsets(offsets, []int32{2, 1}, []int32{3, 4})
	if offsets[0] != 0 || offsets[1] != 5 || offsets[2] != 10 {
		t.Fatalf("fixed: %v", offsets)
	}
}

func BenchmarkDecodeByteArrayOffsets(b *testing.B) {
	n := 256
	prefix := make([]int32, n)
	suffix := make([]int32, n)
	for i := range suffix {
		prefix[i] = 4
		suffix[i] = 4
	}
	offsets := make([]uint32, n+1)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		decodeByteArrayOffsets(offsets, prefix, suffix)
	}
}
