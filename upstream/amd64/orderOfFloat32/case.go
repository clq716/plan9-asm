package parquet

import "testing"

// AVX-512 dispatch is disabled to test the portable assembly branch.
var hasAVX512VL bool

func sample(n, mode int) []float32 {
	a := make([]float32, n)
	for i := range a {
		switch mode {
		case 0:
			a[i] = float32((i*31+13)%137 - 68)
		case 1:
			a[i] = float32(i / 2)
		case 2:
			a[i] = float32((n - i) / 2)
		case 3:
			a[i] = float32(7)
		}
	}
	return a
}

func reference(a []float32) int {
	if len(a) < 2 {
		return 0
	}
	up, down := true, true
	for i := 1; i < len(a); i++ {
		up = up && a[i] >= a[i-1]
		down = down && a[i] <= a[i-1]
	}
	if up {
		return 1
	}
	if down {
		return -1
	}
	return 0
}
func Check(t *testing.T) {

	for _, n := range []int{0, 1, 2, 3, 15, 16, 17, 31, 32, 33, 127, 128, 1023} {
		for mode := 0; mode < 4; mode++ {
			a := sample(n, mode)
			want := reference(a)
			if got := orderOfFloat32(a); got != want {
				t.Fatalf("n=%d mode=%d got=%v want=%v", n, mode, got, want)
			}
		}
	}
}
func Measure(b *testing.B) {
	a := sample(1024, 1)
	b.SetBytes(int64(len(a) * 4))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		orderOfFloat32(a)
	}
}
