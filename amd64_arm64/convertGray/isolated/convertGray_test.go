package imagecodec

import "testing"

// Reference: dst[4i+k] = float64(uint16(src[i]) * 0x101) for k = 0..3.
func TestConvertGray(t *testing.T) {
	src := []byte{0, 1, 2, 127, 255, 64, 13}
	dst := make([]float64, 4*len(src)+8)
	for i := range dst {
		dst[i] = -1 // sentinel
	}
	convertGray(&dst[0], &src[0], len(src))
	for i, g := range src {
		want := float64(uint16(g) * 0x101)
		for k := 0; k < 4; k++ {
			if dst[4*i+k] != want {
				t.Fatalf("dst[%d] = %v, want %v", 4*i+k, dst[4*i+k], want)
			}
		}
	}
	// zero pixels and sentinel area untouched
	for i := 4 * len(src); i < len(dst); i++ {
		if dst[i] != -1 {
			t.Fatalf("sentinel dst[%d] clobbered: %v", i, dst[i])
		}
	}
	convertGray(&dst[0], &src[0], 0) // n = 0 must be a no-op
	for i := range dst {
		want := -1.0
		if i < 4*len(src) {
			want = float64(uint16(src[i/4]) * 0x101)
		}
		if dst[i] != want {
			t.Fatalf("after n=0 dst[%d] = %v, want %v", i, dst[i], want)
		}
	}
}

func BenchmarkConvertGray(b *testing.B) {
	const n = 512
	src := make([]byte, n)
	dst := make([]float64, 4*n)
	b.SetBytes(n)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		convertGray(&dst[0], &src[0], n)
	}
}
