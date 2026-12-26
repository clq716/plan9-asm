package guard

import "testing"

func sample(k int) ([]int8, []int8) {
	x, y := make([]int8, k+1), make([]int8, 4*k+1)
	for i := range x {
		x[i] = int8(i*79 - 128)
	}
	for i := range y {
		y[i] = int8(i*71 + i/(k+1)*13 + 127)
	}
	return x, y
}
func Check_dot4avx2(t *testing.T) {
	for _, k := range []int{0, 32, 64, 96, 128, 288, 512} {
		x, y := sample(k)
		got := [4]int32{1, 2, 3, 4}
		var want [4]int32
		for j := range want {
			for i := 0; i < k; i++ {
				want[j] += int32(x[i]) * int32(y[j*k+i])
			}
		}
		dot4avx2(&x[0], &y[0], k, &got)
		if got != want {
			t.Fatalf("k=%d got=%v want=%v", k, got, want)
		}
	}
}
func Measure_dot4avx2(b *testing.B) {
	const k = 512
	x, y := sample(k)
	var got [4]int32
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dot4avx2(&x[0], &y[0], k, &got)
	}
}

func Check_dot4sse(t *testing.T) {
	for _, k := range []int{0, 16, 32, 64, 96, 128, 288, 512} {
		x, y := sample(k)
		got := [4]int32{1, 2, 3, 4}
		var want [4]int32
		for j := range want {
			for i := 0; i < k; i++ {
				want[j] += int32(x[i]) * int32(y[j*k+i])
			}
		}
		dot4sse(&x[0], &y[0], k, &got)
		if got != want {
			t.Fatalf("k=%d got=%v want=%v", k, got, want)
		}
	}
}
func Measure_dot4sse(b *testing.B) {
	const k = 512
	x, y := sample(k)
	var got [4]int32
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dot4sse(&x[0], &y[0], k, &got)
	}
}
