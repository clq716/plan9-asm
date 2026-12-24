package delta

import (
	"bytes"
	"math/rand"
	"testing"
)

// scalar port of the x128bits contract: the asm keeps the previous 16-byte
// dst window in X0 (reloaded after each value) and writes it as the prefix
// region, so each value = prefix bytes of the previous value + suffix bytes
// from src; values satisfy prefix+suffix = 16 exactly.
func refDecodeByteArray(dst, src []byte, prefix, suffix []int32) int {
	var i, j int
	last := make([]byte, 16) // X0 starts zeroed in the asm
	for k := range suffix {
		p := int(prefix[k])
		n := int(suffix[k])
		i += copy(dst[i:], last[:p])
		i += copy(dst[i:], src[j:j+n])
		j += n
		last = dst[i-16 : i]
	}
	return i
}

// build a valid prefix/suffix encode of random values
func makeDecodeCase(rng *rand.Rand, n int) (src []byte, prefix, suffix []int32, values [][]byte) {
	for k := 0; k < n; k++ {
		p := int32(rng.Intn(16))
		s := make([]byte, 16-int(p))
		rng.Read(s)
		var prev []byte
		if len(values) > 0 {
			prev = values[len(values)-1]
		}
		if len(prev) < 16 {
			prev = append(append(make([]byte, 0), prev...), make([]byte, 16-len(prev))...)
		}
		// value content = prefix bytes of the previous value + suffix
		v := append(append([]byte{}, prev[:p]...), s...)
		values = append(values, v)
		prefix = append(prefix, p)
		suffix = append(suffix, int32(len(s)))
		src = append(src, s...)
	}
	return src, prefix, suffix, values
}

// x128bits contract (used upstream for 16-byte fixed-len values): the
// prefix region of each value is zeroed (prefix bytes are NOT copied from
// the previous value); the suffix bytes are copied from src with a 16-byte
// over-copy. Values must satisfy prefix+suffix = 16.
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
			for i := 0; i < total; i++ {
				if dst[i] != want[i] {
					t.Fatalf("%s iter %d: content mismatch at %d: got %#x want %#x", name, iter, i, dst[i], want[i])
				}
			}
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

func TestDecodeByteArrayAVX2x128bits(t *testing.T) {
	testDecodeFn(t, decodeByteArrayAVX2x128bits, "x128")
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

func BenchmarkDecodeByteArrayAVX2x128bits(b *testing.B) {
	benchmarkDecode(decodeByteArrayAVX2x128bits, b)
}
