package sortedset

import (
	"bytes"
	"math/rand"
	"testing"

)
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
		src := make([]byte, n*1)
		item := make([]byte, 1)
		first := true
		for i := 0; i < n; i++ {
			if first || rng.Intn(3) == 0 {
				rng.Read(item)
				first = false
			}
			copy(src[i*1:], item)
		}
		// keep the sequence sorted for realism (the asm only dedupes equal
		// consecutive items, sorting is not required for the differential)
		dst := make([]byte, len(src)+1)
		got := dedupe1(dst, src)
		want := make([]byte, len(src)+1)
		refN := refDedupe(want, src, 1)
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
	if got := dedupe1(dst, []byte{7, 7, 3, 3, 5}); got != 3 {
		t.Fatalf("fixed: got %d", got)
	}
	if got := dedupe1(dst, nil); got != 0 {
		t.Fatalf("empty: got %d", got)
	}
}

func BenchmarkDedupe(b *testing.B) {
	src := make([]byte, 4096*1)
	rng := rand.New(rand.NewSource(431))
	item := make([]byte, 1)
	for i := 0; i < 4096; i++ {
		if i%8 == 0 {
			rng.Read(item)
		}
		copy(src[i*1:], item)
	}
	dst := make([]byte, len(src))
	b.SetBytes(int64(len(src)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dedupe1(dst, src)
	}
}
