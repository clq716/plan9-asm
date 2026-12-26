package sparse

import "testing"

import "unsafe"

type array struct {
	ptr unsafe.Pointer
	len int
	off uintptr
}
type Uint128Array struct{ array }

func sample(n, step int) ([][16]byte, Uint128Array) {
	// VPGATHERDD reads 4 bytes at each 8-bit input address.
	x := make([][16]byte, n*step+4)
	for i := range x {
		for j := range x[i] {
			x[i][j] = byte(i*91 + 3*j + 7)
		}
	}
	return x, Uint128Array{array{unsafe.Pointer(&x[0]), n, uintptr(step) * unsafe.Sizeof(x[0])}}
}
func Check(t *testing.T) {
	for _, n := range []int{0, 1, 2, 3, 7, 15, 8, 16, 24, 64, 128, 256} {
		for _, step := range []int{1, 2, 3, 7} {
			x, src := sample(n, step)
			m := n
			out := make([][16]byte, m+1)
			want := make([][16]byte, m+1)
			for i := 0; i < n; i++ {
				want[i] = x[i*step]
			}
			out[m], want[m] = x[1], x[1]
			if got := gather128(out[:m], src); got != m {
				t.Fatalf("count got=%d want=%d", got, m)
			}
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
	out := make([][16]byte, n)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		gather128(out, src)
	}
}
