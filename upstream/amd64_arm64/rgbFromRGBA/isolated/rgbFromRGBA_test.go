package imagecodec

import "testing"

// Reference: for each pixel i, dst[3i..3i+2] = src[4i..4i+2] (drop alpha).
// The assembly processes whole multiples of 8 pixels.
func TestRGBFromRGBA(t *testing.T) {
	for _, n := range []int{8, 16, 24} {
		src := make([]byte, 4*n)
		for i := range src {
			src[i] = byte(i * 7 % 256)
		}
		dst := make([]byte, 3*n)
		rgbFromRGBA(&dst[0], &src[0], n)
		for i := 0; i < n; i++ {
			for k := 0; k < 3; k++ {
				if dst[3*i+k] != src[4*i+k] {
					t.Fatalf("n=%d pixel %d ch%d: got %d, want %d", n, i, k, dst[3*i+k], src[4*i+k])
				}
			}
		}
	}
}

func BenchmarkRGBFromRGBA(b *testing.B) {
	const n = 64
	src := make([]byte, 4*n)
	dst := make([]byte, 3*n)
	b.SetBytes(n)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rgbFromRGBA(&dst[0], &src[0], n)
	}
}
