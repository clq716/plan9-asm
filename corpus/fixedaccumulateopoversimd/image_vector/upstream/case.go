package vector

import "testing"
import "slices"

func sample(n int) ([]uint8, []uint32) {
	pixels, src := make([]uint8, n), make([]uint32, n)
	for i := range src {
		pixels[i] = uint8(i*31 + 17)
		src[i] = uint32((i%13 - 6) * 8192)
	}
	return pixels, src
}
func reference(out []uint8, src []uint32) {
	var sum int32
	for i, x := range src {
		sum += int32(x)
		v := sum
		if v < 0 {
			v = -v
		}
		a := min(uint32(v)>>2, 65535)
		out[i] = uint8(((uint32(out[i])*257*(65535-a))/65535 + a) >> 8)
	}
}

func Check(t *testing.T) {

	for n := 0; n <= 128; n++ {
		original, src := sample(n)
		dst := append([]uint8(nil), original...)
		reference(original, src)
		fixedAccumulateOpOverSIMD(dst, src)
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
		fixedAccumulateOpOverSIMD(dst, src)
	}
}
