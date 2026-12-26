package calc

import "testing"

func vectors(n int) ([]float32, []int32, []float32) {
	x := make([]float32, 257)
	for i := range x {
		x[i] = float32(i%17-8) / 4
	}
	indices, values := make([]int32, n+1), make([]float32, n+1)
	for i := 0; i < n; i++ {
		indices[i] = int32((37*i + 101) % len(x))
		values[i] = float32(i%11-5) / 2
	}
	return x, indices, values
}
func Check(t *testing.T) {
	for _, n := range []int{0, 1, 2, 3, 7, 8, 9, 15, 16, 17, 64, 129} {
		x, indices, values := vectors(n)
		var want float32
		for i := 0; i < n; i++ {
			want += x[indices[i]] * values[i]
		}
		got := __sparseDot32Scalar_AVX(&x[0], len(x), &indices[0], &values[0], n)
		if got != want {
			t.Fatalf("n=%d got %g want %g", n, got, want)
		}
	}
}
func Measure(b *testing.B) {
	const n = 128
	x, indices, values := vectors(n)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		__sparseDot32Scalar_AVX(&x[0], len(x), &indices[0], &values[0], n)
	}
}
