package sortedset

import (
	"bytes"
	"testing"
)

// cpuX86 mirrors the upstream segmentio/asm cpu.X86 layout (flag bytes);
// the asm gates on byte0 bit8. Module path is set to
// github.com/segmentio/asm/cpu so the fully-qualified relocation resolves.
type cpuFeatures struct{ flags [2]uint64 }

var X86 = cpuFeatures{flags: [2]uint64{0x100, 0}}

func dedupeGeneric(dst, src []byte, size int) int {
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



func fillSorted(b []byte, n int, seed uint64) []byte {
	out := b[:0]
	var prev uint32
	for i := 0; i < n; i++ {
		seed = seed*6364136223846793005 + 1442695040888963407
		prev += uint32(seed % 3) // sorted, with duplicates
		var v [4]byte
		x := prev
		v[0], v[1], v[2], v[3] = byte(x), byte(x>>8), byte(x>>16), byte(x>>24)
		out = append(out, v[:]...)
	}
	return out
}

func TestDedupe32(t *testing.T) {
	// dedupeGeneric requires len(src) >= element size (32) and a multiple of
	// it; n yields 4n bytes
	for _, n := range []int{0, 8, 16, 32, 64} {
		src := fillSorted(make([]byte, 0, n*4), n, uint64(n)+1)
		dst := make([]byte, len(src))
		refDst := make([]byte, len(src))
		got := dedupe32(dst, src)
		want := dedupeGeneric(refDst, src, 32)
		if got != want {
			t.Fatalf("n=%d: ret = %d, want %d", n, got, want)
		}
		for i := 0; i < got; i++ {
			if dst[i] != refDst[i] {
				t.Fatalf("n=%d: dst[%d] = %d, want %d", n, i, dst[i], refDst[i])
			}
		}
	}
	// all-identical keys collapse to one
	src := make([]byte, 32*8)
	dst := make([]byte, len(src))
	if got := dedupe32(dst, src); got != 32 { // 32 bytes = exactly one deduplicated key
		t.Fatalf("identical keys: got %d, want 32", got)
	}
}

func BenchmarkDedupe32(b *testing.B) {
	src := fillSorted(make([]byte, 0, 256*32), 256, 5)
	dst := make([]byte, len(src))
	b.SetBytes(int64(len(src)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dedupe32(dst, src)
	}
}