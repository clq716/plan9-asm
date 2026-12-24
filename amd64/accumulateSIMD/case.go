package sample

import "testing"

func sample(n int) []float32 {
	deltas := []float32{.25, -.5, -.375, .125, -.75, 1.25, .5, -.5}
	d := make([]float32, n)
	for i := range d {
		d[i] = deltas[i%len(deltas)]
	}
	return d
}
func Check(t *testing.T) {
	src := sample(300)
	for _, n := range []int{0, 1, 2, 3, 4, 5, 7, 8, 9, 15, 16, 17, 41, 58, 79, 96, 256} {
		for offset := 0; offset < 16; offset++ {
			in := src[offset : offset+n]
			dst := make([]byte, 16+n)
			for i := range dst {
				dst[i] = 0xd3
			}
			accumulateSIMD(dst[offset:offset+n], in)
			var total float32
			for i, v := range dst {
				want := byte(0xd3)
				if i >= offset && i < offset+n {
					total += in[i-offset]
					a := total
					if a < 0 {
						a = -a
					}
					if a > 1 {
						a = 1
					}
					want = uint8(a * 255.99998)
				}
				if v != want {
					t.Fatalf("offset=%d n=%d i=%d got=%d want=%d", offset, n, i, v, want)
				}
			}
		}
	}
	var out [4]byte
	accumulateSIMD(out[:0], src[:4])
	if out != [4]byte{} {
		t.Fatal("short destination modified")
	}
}
func Measure(b *testing.B) {
	src := sample(4096)
	dst := make([]byte, len(src))
	b.SetBytes(int64(len(src)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		accumulateSIMD(dst, src)
	}
}
