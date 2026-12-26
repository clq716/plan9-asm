package f32

import (
	"math"
	"testing"
)

type number = float32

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
func reference(n int, x, y, z []number) float64 {
	var acc float64
	for i := 0; i < n; i++ {
		acc += float64(x[2*i+1]) * float64(y[3*i+2])
	}
	return acc
}

func Check(t *testing.T) {
	for _, n := range []int{0, 1, 2, 3, 4, 7, 8, 9, 15, 16, 17, 31, 32, 33, 63, 64, 65, 127, 128, 129, 257} {
		for _, offset := range []int{0, 1, 3} {
			a, x := buffer(2*n, offset, 1)
			c, y := buffer(3*n, offset, 2)
			d, z := buffer(4*n, offset, 3)
			ac := append([]number(nil), a...)
			cc := append([]number(nil), c...)
			want := append([]number(nil), d...)
			expected := reference(n, x, y, want[16+offset:16+offset+len(z)])
			got := DdotInc(x, y, uintptr(n), 2, 3, 1, 2)
			closeValue(t, n, -1, float64(got), expected)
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
	n := 1024
	_, x := buffer(2*n, 0, 1)
	_, y := buffer(3*n, 0, 2)
	_, z := buffer(4*n, 0, 3)
	_, _, _ = x, y, z
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		DdotInc(x, y, uintptr(n), 2, 3, 1, 2)
	}
}
