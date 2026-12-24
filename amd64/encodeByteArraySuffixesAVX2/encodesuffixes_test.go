package delta

import (
	"bytes"
	"math/rand"
	"testing"
)

// scalar semantics of the asm: for each value k, skip prefix[k] bytes of src
// then copy suffix[k] bytes from src to dst; stops at a suffix longer than 128
// (left to memmove), or when fewer than 32 bytes of dst remain.
func TestEncodeByteArraySuffixesAVX2Full(t *testing.T) {
	rng := rand.New(rand.NewSource(324))
	for iter := 0; iter < 60; iter++ {
		n := 1 + rng.Intn(24)
		src := make([]byte, 0)
		prefix := make([]int32, n)
		suffix := make([]int32, n)
		var want []byte
		for k := 0; k < n; k++ {
			p := int32(rng.Intn(17))
			s := make([]byte, rng.Intn(32))
			rng.Read(s)
			prefix[k] = p
			suffix[k] = int32(len(s))
			src = append(src, make([]byte, p)...)
			src = append(src, s...)
			want = append(want, s...)
		}
		dst := make([]byte, len(want)+128)
		i, j, k := encodeByteArraySuffixesAVX2(dst, src, prefix, suffix)
		if i != len(src) || j != len(want) || k != n {
			t.Fatalf("iter %d: got (i=%d j=%d k=%d) want (%d %d %d)", iter, i, j, k, len(src), len(want), n)
		}
		if !bytes.Equal(dst[:j], want) {
			t.Fatalf("iter %d: dst content mismatch", iter)
		}
	}
	// fixed vector: one value, prefix 2 suffix 3
	src := []byte{0xff, 0xff, 'a', 'b', 'c'}
	dst := make([]byte, 64)
	i, j, k := encodeByteArraySuffixesAVX2(dst, src, []int32{2}, []int32{3})
	if i != 5 || j != 3 || k != 1 || string(dst[:3]) != "abc" {
		t.Fatalf("fixed: i=%d j=%d k=%d dst=%q", i, j, k, dst[:3])
	}
}

func TestEncodeByteArraySuffixesAVX2Stop(t *testing.T) {
	// a suffix longer than 128 stops the loop before that value
	src := make([]byte, 300)
	prefix := []int32{2, 0, 0}
	suffix := []int32{3, 200, 4}
	dst := make([]byte, 1024)
	i, j, k := encodeByteArraySuffixesAVX2(dst, src, prefix, suffix)
	if k != 1 || i != 5 || j != 3 {
		t.Fatalf("stop at big suffix: i=%d j=%d k=%d", i, j, k)
	}
	if string(dst[:3]) != string(src[2:5]) {
		t.Fatalf("stop content: %q", dst[:3])
	}
}

func BenchmarkEncodeByteArraySuffixesAVX2(b *testing.B) {
	n := 256
	src := make([]byte, 0)
	prefix := make([]int32, n)
	suffix := make([]int32, n)
	var total int
	for k := 0; k < n; k++ {
		prefix[k] = 8
		suffix[k] = 8
		src = append(src, make([]byte, 16)...)
		total += 8
	}
	dst := make([]byte, total+128)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		encodeByteArraySuffixesAVX2(dst, src, prefix, suffix)
	}
}
