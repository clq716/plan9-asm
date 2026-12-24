package sparse

import "testing"

import "unsafe"

type array struct {
	ptr unsafe.Pointer
	len int
	off uintptr
}
type Uint8Array struct{ array }

func sample(n, step int) ([]uint8, Uint8Array) {
	// VPGATHERDD reads 4 bytes at each 8-bit input address.
	x := make([]uint8, n*step+4)
	for i := range x {
		x[i] = uint8((i*53 + i/3 + 23) ^ (i >> 2))
	}
	return x, Uint8Array{array{unsafe.Pointer(&x[0]), n, uintptr(step) * unsafe.Sizeof(x[0])}}
}
func Check_gatherBitsAVX2(t *testing.T) {
	for _, n := range []int{8, 16, 24, 64, 128, 256} {
		for _, step := range []int{1, 2, 3, 7} {
			x, src := sample(n, step)
			m := n / 8
			out := make([]uint8, m+1)
			want := make([]uint8, m+1)
			for i := 0; i < n; i++ {
				want[i/8] |= (x[i*step] & 1) << uint(i%8)
			}
			out[m], want[m] = x[1], x[1]
			gatherBitsAVX2(out[:m], src)
			for i := range out {
				if out[i] != want[i] {
					t.Fatalf("n=%d stride=%d index=%d got=%v want=%v", n, step, i, out[i], want[i])
				}
			}
		}
	}
}
func Measure_gatherBitsAVX2(b *testing.B) {
	const n = 1024
	_, src := sample(n, 3)
	out := make([]uint8, n/8)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		gatherBitsAVX2(out, src)
	}
}

func Check_gatherBitsDefault(t *testing.T) {
	for _, n := range []int{8, 16, 24, 64, 128, 256} {
		for _, step := range []int{1, 2, 3, 7} {
			x, src := sample(n, step)
			m := n / 8
			out := make([]uint8, m+1)
			want := make([]uint8, m+1)
			for i := 0; i < n; i++ {
				want[i/8] |= (x[i*step] & 1) << uint(i%8)
			}
			out[m], want[m] = x[1], x[1]
			gatherBitsDefault(out[:m], src)
			for i := range out {
				if out[i] != want[i] {
					t.Fatalf("n=%d stride=%d index=%d got=%v want=%v", n, step, i, out[i], want[i])
				}
			}
		}
	}
}
func Measure_gatherBitsDefault(b *testing.B) {
	const n = 1024
	_, src := sample(n, 3)
	out := make([]uint8, n/8)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		gatherBitsDefault(out, src)
	}
}
