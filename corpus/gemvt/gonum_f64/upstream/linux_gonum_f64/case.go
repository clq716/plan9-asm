package f64

import (
	"math"
	"testing"
)

type number = float64

// Guard zones catch writes past either end and writes to read-only inputs.
func buffer(size, offset, seed int) (storage, region []number) {
	start := 16 + offset
	storage = make([]number, start+size+16)
	for i := range storage {
		storage[i] = -3072
	}
	region = storage[start : start+size : start+size]
	for i := range region {
		v := ((i+seed)*7)%19 - 9
		if seed == 2 && v == 0 {
			v = 4
		}
		region[i] = number(v) / 4
	}
	return
}
func closeValue(t *testing.T, n, i int, got, want float64) {
	t.Helper()
	if got != want && !(math.Abs(got-want) <= 1e-12*math.Max(1, math.Abs(want))) {
		t.Fatalf("length %d index %d got %.15g want %.15g", n, i, got, want)
	}
}
func reference(m, n, lda, s int, x, y, z []number) {
	for i := 0; i < n; i++ {
		v := number(0)
		for j := 0; j < m; j++ {
			v += y[j*lda+i] * x[j*s]
		}
		z[i*s] = 0.5*z[i*s] - 0.75*v
	}
}

func Check(t *testing.T) {
	for _, n := range []int{1, 2, 3, 4, 7, 8, 9, 15, 16, 17, 32, 33, 65} {
		for _, offset := range []int{0, 1, 3} {
			m, lda, s := 5, n+3, 1+offset%2
			a, x := buffer(m*s, offset, 1)
			c, y := buffer(m*lda, offset, 2)
			d, z := buffer(n*s, offset, 3)
			ac := append([]number(nil), a...)
			cc := append([]number(nil), c...)
			want := append([]number(nil), d...)
			reference(m, n, lda, s, x, y, want[16+offset:16+offset+len(z)])
			GemvT(uintptr(m), uintptr(n), -0.75, y, uintptr(lda), x, uintptr(s), 0.5, z, uintptr(s))
			for i := range d {
				closeValue(t, n, i, float64(d[i]), float64(want[i]))
			}
			for i := range a {
				if a[i] != ac[i] {
					t.Fatalf("modified x at %d", i)
				}
			}
			for i := range c {
				if c[i] != cc[i] {
					t.Fatalf("modified y at %d", i)
				}
			}
		}
	}
}
func Measure(b *testing.B) {
	n := 128
	m, lda, s := 5, n+3, 1
	_, x := buffer(m*s, 0, 1)
	_, y := buffer(m*lda, 0, 2)
	_, z := buffer(n*s, 0, 3)
	_, _, _ = x, y, z
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		GemvT(uintptr(m), uintptr(n), -0.75, y, uintptr(lda), x, uintptr(s), 0.5, z, uintptr(s))
	}
}
