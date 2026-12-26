//go:build amd64

// Differential test of matrixAVX2small and matrixSSE2small against a pure Go
// reference: dst[i] is the XOR of src[j][i] over every source slice.
package xor

import (
	"math/rand"
	"testing"
)

var matrixSizes = []int{1, 2, 3, 7, 8, 15, 16, 17, 31, 32, 33, 63, 64, 65,
	127, 128, 129, 191, 255, 256, 257, 511, 512, 513, 1024}

var matrixCounts = []int{2, 3, 4, 5}

func matrixInputs(size, count int, seed int64) [][]byte {
	prng := rand.New(rand.NewSource(seed))
	src := make([][]byte, count)
	for j := range src {
		src[j] = make([]byte, size)
		for i := range src[j] {
			src[j][i] = byte(prng.Intn(256))
		}
	}
	return src
}

// refMatrix is the pure Go reference: the XOR of every source slice.
func refMatrix(dst []byte, src [][]byte) {
	for i := range dst {
		var v byte
		for _, s := range src {
			v ^= s[i]
		}
		dst[i] = v
	}
}

func TestMatrixAVX2small(t *testing.T) {
	for _, size := range matrixSizes {
		for _, count := range matrixCounts {
			src := matrixInputs(size, count, int64(size*10+count))
			want := make([]byte, size)
			refMatrix(want, src)

			got := make([]byte, size)
			matrixAVX2small(got, src)
			for i := range want {
				if got[i] != want[i] {
					t.Fatalf("size=%d count=%d: dst[%d] = %#x, want %#x", size, count, i, got[i], want[i])
				}
			}
		}
	}
}

func TestMatrixSSE2small(t *testing.T) {
	for _, size := range matrixSizes {
		for _, count := range matrixCounts {
			src := matrixInputs(size, count, int64(size*10+count))
			want := make([]byte, size)
			refMatrix(want, src)

			got := make([]byte, size)
			matrixSSE2small(got, src)
			for i := range want {
				if got[i] != want[i] {
					t.Fatalf("size=%d count=%d: dst[%d] = %#x, want %#x", size, count, i, got[i], want[i])
				}
			}
		}
	}
}

func TestMatrixSmallAgreeAndAlias(t *testing.T) {
	for _, size := range matrixSizes {
		for _, count := range matrixCounts {
			src := matrixInputs(size, count, int64(size*7+count))
			want := make([]byte, size)
			refMatrix(want, src)

			avx := make([]byte, size)
			sse := make([]byte, size)
			matrixAVX2small(avx, src)
			matrixSSE2small(sse, src)
			for i := range want {
				if avx[i] != sse[i] {
					t.Fatalf("size=%d count=%d: AVX2 dst[%d] = %#x, SSE2 = %#x", size, count, i, avx[i], sse[i])
				}
			}

			// dst aliases src[0]: an in-place accumulation of the remaining
			// sources, which the chunked loops must still produce exactly.
			inPlace := make([]byte, size)
			copy(inPlace, src[0])
			matrixAVX2small(inPlace, append([][]byte{inPlace}, src[1:]...))
			for i := range want {
				if inPlace[i] != want[i] {
					t.Fatalf("size=%d count=%d: in-place dst[%d] = %#x, want %#x", size, count, i, inPlace[i], want[i])
				}
			}
		}
	}
}

func TestMatrixSmallKnownBytes(t *testing.T) {
	src := [][]byte{
		{0x0f, 0xf0, 0xaa, 0x55},
		{0xf0, 0x0f, 0x55, 0xaa},
		{0xff, 0xff, 0x00, 0xff},
	}
	want := []byte{0x00, 0x00, 0xff, 0x00} // 0x55^0xaa^0xff per column
	got := make([]byte, len(want))
	matrixAVX2small(got, src)
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("AVX2 dst[%d] = %#x, want %#x", i, got[i], want[i])
		}
	}
	matrixSSE2small(got, src)
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("SSE2 dst[%d] = %#x, want %#x", i, got[i], want[i])
		}
	}
}

var benchSrc = matrixInputs(1024, 4, 1)
var benchDst = make([]byte, 1024)

func BenchmarkMatrixAVX2small(b *testing.B) {
	b.SetBytes(1024)
	for i := 0; i < b.N; i++ {
		matrixAVX2small(benchDst, benchSrc)
	}
}

func BenchmarkMatrixSSE2small(b *testing.B) {
	b.SetBytes(1024)
	for i := 0; i < b.N; i++ {
		matrixSSE2small(benchDst, benchSrc)
	}
}
