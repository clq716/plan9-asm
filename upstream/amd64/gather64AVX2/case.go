package sparse

import "testing"

import "unsafe"

type array struct {
	ptr unsafe.Pointer
	len int
	off uintptr
}
type Uint64Array struct{ array }

func sample(n, step int) ([]uint64, Uint64Array) {
	// VPGATHERDD reads 4 bytes at each 8-bit input address.
	x := make([]uint64, n*step+4)
	for i := range x {
		x[i] = uint64((i*53 + i/3 + 23) ^ (i >> 2))
	}
	return x, Uint64Array{array{unsafe.Pointer(&x[0]), n, uintptr(step) * unsafe.Sizeof(x[0])}}
}
func Check(t *testing.T) {
	for _, n := range []int{4, 12, 8, 16, 24, 64, 128, 256} {
		for _, step := range []int{1, 2, 3, 7} {
			x, src := sample(n, step)
			m := n
			out := make([]uint64, m+1)
			want := make([]uint64, m+1)
			for i := 0; i < n; i++ {
				want[i] = x[i*step]
			}
			out[m], want[m] = x[1], x[1]
			gather64AVX2(out[:m], src)
			for i := range out {
				if out[i] != want[i] {
					t.Fatalf("n=%d stride=%d index=%d got=%v want=%v", n, step, i, out[i], want[i])
				}
			}
		}
	}
}
func Measure(b *testing.B) {
	const n = 1024
	_, src := sample(n, 3)
	out := make([]uint64, n)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		gather64AVX2(out, src)
	}
}
