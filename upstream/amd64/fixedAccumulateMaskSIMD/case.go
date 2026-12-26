package vector

import "testing"
import "slices"

func sample(n int) ([]uint32, []uint32) {
	pixels, src := make([]uint32, n), make([]uint32, n)
	for i := range src {
		pixels[i] = uint32(i*31 + 17)
		src[i] = uint32((i%13 - 6) * 8192)
	}
	return pixels, src
}
func reference(out []uint32, src []uint32) {
	var sum int32
	for i, x := range src {
		sum += int32(x)
		v := sum
		if v < 0 {
			v = -v
		}
		a := min(uint32(v)>>2, 65535)
		out[i] = a
	}
}

func Check(t *testing.T) {

	for n := 0; n <= 128; n++ {
		original, src := sample(n)
		dst := append([]uint32(nil), src...)
		reference(original, src)
		fixedAccumulateMaskSIMD(dst)
		if !slices.Equal(dst, original) {
			t.Fatalf("n=%d got=%v want=%v", n, dst, original)
		}
	}

}
func Measure(b *testing.B) {
	_, dst := sample(1024)
	b.SetBytes(int64(4096))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fixedAccumulateMaskSIMD(dst)
	}
}
