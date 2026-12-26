package asm

import "testing"

func vectors(n int) ([]float32, []float32) {
	x, y := make([]float32, 2*n+1), make([]float32, n+1)
	for i := range x {
		x[i] = float32(i*7%23-11) / 8
	}
	for i := range y {
		y[i] = float32(i*17%19-9) / 4
	}
	return x, y
}
func Check(t *testing.T) {
	for _, n := range []int{1, 2, 3, 4, 7, 8, 9, 15, 16, 17, 31, 32, 33, 63, 64, 65, 96, 127, 128, 129, 257, 1024} {
		x, y := vectors(n)
		var want float32
		for i := 0; i < n; i++ {
			want += (x[i] - y[i]) * (x[i] - y[i])
		}
		if got := L2(x[:n], y[:n]); got != want {
			t.Fatalf("n=%d got=%v want=%v", n, got, want)
		}
	}
}
func Measure(b *testing.B) {
	const n = 1024
	x, y := vectors(n)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		L2(x[:n], y[:n])
	}
}
