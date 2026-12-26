package delta

// blockSize matches the #define in the *_amd64.s files and upstream
// encoding/delta/binary_packed.go. rotateLeft32 is referenced by the
// blockDeltaInt32AVX2 assembly (VPERMD index pattern [7,0,1,2,3,4,5,6]).

import "testing"

const blockSize = 128

var rotateLeft32 = [8]uint32{7, 0, 1, 2, 3, 4, 5, 6}

// deterministic pseudo-random fills (LCG, reproducible)
func fill32(b *[blockSize]int32) {
	seed := uint64(0x51ed270b)
	for i := range b {
		seed = seed*6364136223846793005 + 1442695040888963407
		b[i] = int32(seed >> 33)
	}
}

func fill64(b *[blockSize]int64) {
	seed := uint64(0x2545f4914f6cdd1d)
	for i := range b {
		seed = seed*6364136223846793005 + 1442695040888963407
		b[i] = int64(seed>>2) - (int64(1) << 60)
	}
}

// pure-Go references from upstream parquet-go encoding/delta/binary_packed.go
func refDelta32(block *[blockSize]int32, lastValue int32) int32 {
	for i, v := range block {
		block[i], lastValue = v-lastValue, v
	}
	return lastValue
}

func refDelta64(block *[blockSize]int64, lastValue int64) int64 {
	for i, v := range block {
		block[i], lastValue = v-lastValue, v
	}
	return lastValue
}


func TestBlockDeltaInt64AVX2(t *testing.T) {
	var b [blockSize]int64
	fill64(&b)
	ref := b
	last := int64(-987654321)
	wantLast := refDelta64(&ref, last)
	gotLast := blockDeltaInt64AVX2(&b, last)
	if gotLast != wantLast {
		t.Fatalf("ret = %d, want %d", gotLast, wantLast)
	}
	for i := range b {
		if b[i] != ref[i] {
			t.Fatalf("block[%d] = %d, want %d", i, b[i], ref[i])
		}
	}
}

func BenchmarkBlockDeltaInt64AVX2(b *testing.B) {
	var blk [blockSize]int64
	fill64(&blk)
	b.SetBytes(8 * blockSize)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		blockDeltaInt64AVX2(&blk, int64(i))
	}
}
