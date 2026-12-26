package s2

import (
	"math/rand"
	"testing"
)

const (
	tagCopy1 = 1
	tagCopy2 = 2
	tagCopy4 = 3
)

// Reference: upstream s2 encode_go.go emitCopyNoRepeat (mirrored verbatim).
func mirrorEmitCopyNoRepeat(dst []byte, offset, length int) int {
	if offset >= 65536 {
		i := 0
		if length > 64 {
			dst[4] = uint8(offset >> 24)
			dst[3] = uint8(offset >> 16)
			dst[2] = uint8(offset >> 8)
			dst[1] = uint8(offset)
			dst[0] = 63<<2 | tagCopy4
			length -= 64
			if length >= 4 {
				return 5 + mirrorEmitCopyNoRepeat(dst[5:], offset, length)
			}
			i = 5
		}
		if length == 0 {
			return i
		}
		dst[i+0] = uint8(length-1)<<2 | tagCopy4
		dst[i+1] = uint8(offset)
		dst[i+2] = uint8(offset >> 8)
		dst[i+3] = uint8(offset >> 16)
		dst[i+4] = uint8(offset >> 24)
		return i + 5
	}
	if length > 64 {
		dst[2] = uint8(offset >> 8)
		dst[1] = uint8(offset)
		dst[0] = 59<<2 | tagCopy2
		length -= 60
		return 3 + mirrorEmitCopyNoRepeat(dst[3:], offset, length)
	}
	if length >= 12 || offset >= 2048 {
		dst[2] = uint8(offset >> 8)
		dst[1] = uint8(offset)
		dst[0] = uint8(length-1)<<2 | tagCopy2
		return 3
	}
	dst[1] = uint8(offset)
	dst[0] = uint8(offset>>8)<<5 | uint8(length-4)<<2 | tagCopy1
	return 2
}

func TestEmitCopyNoRepeat(t *testing.T) {
	rng := rand.New(rand.NewSource(2837311))
	for i := 0; i < 128; i++ {
		offset := 1 + rng.Intn(70000)
		length := 4 + rng.Intn(200)
		dst := make([]byte, 4096)
		got := emitCopyNoRepeat(dst, offset, length)
		ref := make([]byte, 4096)
		want := mirrorEmitCopyNoRepeat(ref, offset, length)
		if got != want {
			t.Fatalf("case %d off=%d len=%d: got %d bytes want %d", i, offset, length, got, want)
		}
		for j := 0; j < want; j++ {
			if dst[j] != ref[j] {
				t.Fatalf("case %d byte %d: got %#x want %#x", i, j, dst[j], ref[j])
			}
		}
	}
}

func BenchmarkEmitCopyNoRepeat(b *testing.B) {
	dst := make([]byte, 256)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		emitCopyNoRepeat(dst, 4096, 100)
	}
}
