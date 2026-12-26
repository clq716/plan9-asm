package delta

import (
	"bytes"
	"math/rand"
	"testing"
)

// scalar port of the upstream decode loop (byte_array_amd64.go decodeByteArray
// tail): each value = prefix bytes copied from the previous value + suffix
// bytes copied from src.
func refDecodeByteArray(dst, src []byte, prefix, suffix []int32) int {
	var lastValue []byte
	var i, j int
	for k := range suffix {
		p := int(prefix[k])
		n := int(suffix[k])
		lastValueOffset := i
		i += copy(dst[i:], lastValue[:p])
		i += copy(dst[i:], src[j:j+n])
		j += n
		lastValue = dst[lastValueOffset:i]
	}
	return i
}

// build a valid prefix/suffix encode of random values
func makeDecodeCase(rng *rand.Rand, n int) (src []byte, prefix, suffix []int32, values [][]byte) {
	var last []byte
	for k := 0; k < n; k++ {
		p := 0
		if k > 0 && rng.Intn(2) == 0 {
			p = rng.Intn(len(last) + 1)
		}
		s := make([]byte, rng.Intn(48))
		rng.Read(s)
		v := append(append([]byte{}, last[:p]...), s...)
		values = append(values, v)
		prefix = append(prefix, int32(p))
		suffix = append(suffix, int32(len(s)))
		src = append(src, s...)
		last = v
	}
	return src, prefix, suffix, values
}

func testDecodeFn(t *testing.T, decode func(dst, src []byte, prefix, suffix []int32) int, name string) {
	rng := rand.New(rand.NewSource(322))
	for iter := 0; iter < 60; iter++ {
		n := 1 + rng.Intn(24)
		src, prefix, suffix, values := makeDecodeCase(rng, n)
		total := len(src)
		for k := range suffix {
			total += int(prefix[k])
		}
		dst := make([]byte, total+64) // asm over-copies up to 32 bytes per value
		got := decode(dst, src, prefix, suffix)
		if got != total {
			t.Fatalf("%s iter %d: got %d want %d", name, iter, got, total)
		}
		want := make([]byte, total+64)
		refDecodeByteArray(want, src, prefix, suffix)
		if !bytes.Equal(dst[:total], want[:total]) {
			t.Fatalf("%s iter %d: content mismatch", name, iter)
		}
		// cross-check the decoded values round-trip
		pos := 0
		for k, v := range values {
			if !bytes.Equal(dst[pos:pos+len(v)], v) {
				t.Fatalf("%s iter %d value %d mismatch", name, iter, k)
			}
			pos += len(v)
		}
	}
}

func TestDecodeByteArrayAVX2(t *testing.T) {
	testDecodeFn(t, decodeByteArrayAVX2, "avx2")
}

func benchmarkDecode(decode func(dst, src []byte, prefix, suffix []int32) int, b *testing.B) {
	rng := rand.New(rand.NewSource(323))
	src, prefix, suffix, values := makeDecodeCase(rng, 512)
	total := len(src)
	for k := range suffix {
		total += int(prefix[k])
	}
	dst := make([]byte, total+64)
	b.SetBytes(int64(total))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		decode(dst, src, prefix, suffix)
	}
	_ = values
}

func BenchmarkDecodeByteArrayAVX2(b *testing.B) {
	benchmarkDecode(decodeByteArrayAVX2, b)
}
