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

// Reference: upstream s2 encode_go.go emitRepeat (mirrored verbatim).
func mirrorEmitRepeat(dst []byte, offset, length int) int {
	length -= 4
	if length <= 4 {
		dst[0] = uint8(length)<<2 | tagCopy1
		dst[1] = 0
		return 2
	}
	if length < 8 && offset < 2048 {
		dst[1] = uint8(offset)
		dst[0] = uint8(offset>>8)<<5 | uint8(length)<<2 | tagCopy1
		return 2
	}
	if length < (1<<8)+4 {
		length -= 4
		dst[2] = uint8(length)
		dst[1] = 0
		dst[0] = 5<<2 | tagCopy1
		return 3
	}
	if length < (1<<16)+(1<<8) {
		length -= 1 << 8
		dst[3] = uint8(length >> 8)
		dst[2] = uint8(length >> 0)
		dst[1] = 0
		dst[0] = 6<<2 | tagCopy1
		return 4
	}
	const maxRepeat = (1 << 24) - 1
	length -= 1 << 16
	left := 0
	if length > maxRepeat {
		left = length - maxRepeat + 4
		length = maxRepeat - 4
	}
	dst[4] = uint8(length >> 16)
	dst[3] = uint8(length >> 8)
	dst[2] = uint8(length >> 0)
	dst[1] = 0
	dst[0] = 7<<2 | tagCopy1
	if left > 0 {
		return 5 + mirrorEmitRepeat(dst[5:], offset, left)
	}
	return 5
}

func TestEmitRepeat(t *testing.T) {
	rng := rand.New(rand.NewSource(2837312))
	for i := 0; i < 128; i++ {
		offset := 1 + rng.Intn(70000)
		length := 4 + rng.Intn(300)
		dst := make([]byte, 4096)
		got := emitRepeat(dst, offset, length)
		ref := make([]byte, 4096)
		want := mirrorEmitRepeat(ref, offset, length)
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

func BenchmarkEmitRepeat(b *testing.B) {
	dst := make([]byte, 256)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		emitRepeat(dst, 4096, 100)
	}
}
