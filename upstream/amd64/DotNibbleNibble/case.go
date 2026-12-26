package asm

import "testing"

func vectors(n int) ([]byte, []byte) {
	x, y := make([]byte, 2*n+1), make([]byte, n+1)
	for i := range x {
		x[i] = byte(i*79 + 255)
	}
	for i := range y {
		y[i] = byte(i*97 + 151)
	}
	return x, y
}
func Check_dotNibbleNibbleAVX2Asm(t *testing.T) {
	for _, n := range []int{1, 2, 3, 4, 7, 8, 9, 15, 16, 17, 31, 32, 33, 63, 64, 65, 96, 127, 128, 129, 257, 1024} {
		x, y := vectors(n)
		var want uint32
		for i := 0; i < n; i++ {
			want += uint32(x[i]&15)*uint32(y[i]&15) + uint32(x[i]>>4)*uint32(y[i]>>4)
		}
		if got := dotNibbleNibbleAVX2Asm(&x[0], &y[0], n); got != want {
			t.Fatalf("n=%d got=%v want=%v", n, got, want)
		}
	}
}
func Measure_dotNibbleNibbleAVX2Asm(b *testing.B) {
	const n = 1024
	x, y := vectors(n)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dotNibbleNibbleAVX2Asm(&x[0], &y[0], n)
	}
}

func Check_dotNibbleNibbleVNNI512Asm(t *testing.T) {
	for _, n := range []int{1, 2, 3, 4, 7, 8, 9, 15, 16, 17, 31, 32, 33, 63, 64, 65, 96, 127, 128, 129, 257, 1024} {
		x, y := vectors(n)
		var want uint32
		for i := 0; i < n; i++ {
			want += uint32(x[i]&15)*uint32(y[i]&15) + uint32(x[i]>>4)*uint32(y[i]>>4)
		}
		if got := dotNibbleNibbleVNNI512Asm(&x[0], &y[0], n); got != want {
			t.Fatalf("n=%d got=%v want=%v", n, got, want)
		}
	}
}
func Measure_dotNibbleNibbleVNNI512Asm(b *testing.B) {
	const n = 1024
	x, y := vectors(n)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dotNibbleNibbleVNNI512Asm(&x[0], &y[0], n)
	}
}
