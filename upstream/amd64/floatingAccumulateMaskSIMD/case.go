package vector

import "testing"
import "slices"

func sample(n int) ([]uint32, []float32) {
	pixels, src := make([]uint32, n), make([]float32, n)
	for i := range src {
		pixels[i] = uint32(i*31 + 17)
		src[i] = float32(i%13-6) / 32
	}
	return pixels, src
}
func reference(out []uint32, src []float32) {
	var sum float32
	for i, x := range src {
		sum += float32(x)
		v := sum
		if v < 0 {
			v = -v
		}
		a := uint32(min(v, 1.0) * 65535.996)
		out[i] = a
	}
}

func Check(t *testing.T) {

	for n := 0; n <= 128; n++ {
		original, src := sample(n)
		dst := append([]uint32(nil), original...)
		reference(original, src)
		floatingAccumulateMaskSIMD(dst, src)
		if !slices.Equal(dst, original) {
			t.Fatalf("n=%d got=%v want=%v", n, dst, original)
		}
	}

}
func Measure(b *testing.B) {
	dst, src := sample(1024)
	b.SetBytes(int64(4096))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		floatingAccumulateMaskSIMD(dst, src)
	}
}
