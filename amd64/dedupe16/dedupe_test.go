package sortedset

import (
	"bytes"
	"math/rand"
	"testing"

)

// X86 stands in for github.com/segmentio/asm/cpu.X86 (upstream x86.CPU
// bitset): bit 8 is AVX2, which this assembly tests to select its fast path.
// The directory's go.mod module path is the upstream cpu package path, so
// the unmodified assembly reference resolves here.
var X86 uint64 = 1 << 8
// upstream sortedset/dedupe.go dedupeGeneric: removes consecutive duplicate
// items of the given size from a sorted sequence, returns the result length
// in bytes.
func refDedupe(dst, src []byte, size int) int {
	if len(src) == 0 {
		return 0
	}
	i := size
	j := size
	copy(dst, src[:size])
	for i < len(src) {
		if !bytes.Equal(src[i-size:i], src[i:i+size]) {
			copy(dst[j:], src[i:i+size])
			j += size
		}
		i += size
	}
	return j
}

func TestDedupe(t *testing.T) {
	rng := rand.New(rand.NewSource(430))
	for iter := 0; iter < 200; iter++ {
		n := rng.Intn(32)
		src := make([]byte, n*16)
		item := make([]byte, 16)
		first := true
		for i := 0; i < n; i++ {
			if first || rng.Intn(3) == 0 {
				rng.Read(item)
				first = false
			}
			copy(src[i*16:], item)
		}
		// keep the sequence sorted for realism (the asm only dedupes equal
		// consecutive items, sorting is not required for the differential)
		dst := make([]byte, len(src)+16)
		got := dedupe16(dst, src)
		want := make([]byte, len(src)+16)
		refN := refDedupe(want, src, 16)
		if got != refN {
			t.Fatalf("iter %d: got %d want %d", iter, got, refN)
		}
		for i := 0; i < refN; i++ {
			if dst[i] != want[i] {
				t.Fatalf("iter %d: byte %d got %#x want %#x", iter, i, dst[i], want[i])
			}
		}
	}
	// fixed vectors
	dst := make([]byte, 16)
	if got := dedupe16(dst, []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}); got != 16 {
		t.Fatalf("fixed: got %d", got)
	}
	if got := dedupe16(dst, nil); got != 0 {
		t.Fatalf("empty: got %d", got)
	}
}

func BenchmarkDedupe(b *testing.B) {
	src := make([]byte, 4096*16)
	rng := rand.New(rand.NewSource(431))
	item := make([]byte, 16)
	for i := 0; i < 4096; i++ {
		if i%8 == 0 {
			rng.Read(item)
		}
		copy(src[i*16:], item)
	}
	dst := make([]byte, len(src))
	b.SetBytes(int64(len(src)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dedupe16(dst, src)
	}
}
