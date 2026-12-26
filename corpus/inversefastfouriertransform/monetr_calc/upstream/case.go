package calc

import (
	"math"
	"math/cmplx"
	"testing"
)

const count = 4096
const inverse = true

// Build a radix-2 transform in Go, independent of the assembly's precomputed tables.
func reference(x []complex128, sign float64) []complex128 {
	n := len(x)
	if n == 1 {
		return []complex128{x[0]}
	}
	even, odd := make([]complex128, n/2), make([]complex128, n/2)
	for i := range even {
		even[i] = x[2*i]
		odd[i] = x[2*i+1]
	}
	a, b := reference(even, sign), reference(odd, sign)
	y := make([]complex128, n)
	for i := range a {
		f := cmplx.Rect(1, sign*2*math.Pi*float64(i)/float64(n)) * b[i]
		y[i], y[i+n/2] = a[i]+f, a[i]-f
	}
	return y
}
func series() []complex128 {
	x := make([]complex128, count)
	for i := range x {
		x[i] = complex(float64(i%31-15)/8, float64(i%17-8)/8)
	}
	return x
}
func Check___inverseFastFourierTransform_AVX(t *testing.T) {
	pulse := make([]complex128, count)
	pulse[count-1] = 1 + 2i
	for _, src := range [][]complex128{pulse, series()} {
		sign := -1.0
		if inverse {
			sign = 1
		}
		want := reference(src, sign)
		data := make([]complex128, count+2)
		data[0], data[count+1] = 3i, -3i
		dst := data[1 : count+1 : count+1]
		__inverseFastFourierTransform_AVX(dst, src)
		for i, v := range want {
			if inverse {
				v /= count
			}
			if !(cmplx.Abs(dst[i]-v) <= 1e-9*math.Max(1, cmplx.Abs(v))) {
				t.Fatalf("frequency %d got %v want %v", i, dst[i], v)
			}
		}
		if data[0] != 3i || data[count+1] != -3i {
			t.Fatal("out-of-bounds write")
		}
	}
}
func Measure___inverseFastFourierTransform_AVX(b *testing.B) {
	src, dst := series(), make([]complex128, count)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		__inverseFastFourierTransform_AVX(dst, src)
	}
}

func Check___inverseFastFourierTransform_AVX512(t *testing.T) {
	pulse := make([]complex128, count)
	pulse[count-1] = 1 + 2i
	for _, src := range [][]complex128{pulse, series()} {
		sign := -1.0
		if inverse {
			sign = 1
		}
		want := reference(src, sign)
		data := make([]complex128, count+2)
		data[0], data[count+1] = 3i, -3i
		dst := data[1 : count+1 : count+1]
		__inverseFastFourierTransform_AVX512(dst, src)
		for i, v := range want {
			if inverse {
				v /= count
			}
			if !(cmplx.Abs(dst[i]-v) <= 1e-9*math.Max(1, cmplx.Abs(v))) {
				t.Fatalf("frequency %d got %v want %v", i, dst[i], v)
			}
		}
		if data[0] != 3i || data[count+1] != -3i {
			t.Fatal("out-of-bounds write")
		}
	}
}
func Measure___inverseFastFourierTransform_AVX512(b *testing.B) {
	src, dst := series(), make([]complex128, count)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		__inverseFastFourierTransform_AVX512(dst, src)
	}
}

func Check___inverseFastFourierTransform_AVX_FMA(t *testing.T) {
	pulse := make([]complex128, count)
	pulse[count-1] = 1 + 2i
	for _, src := range [][]complex128{pulse, series()} {
		sign := -1.0
		if inverse {
			sign = 1
		}
		want := reference(src, sign)
		data := make([]complex128, count+2)
		data[0], data[count+1] = 3i, -3i
		dst := data[1 : count+1 : count+1]
		__inverseFastFourierTransform_AVX_FMA(dst, src)
		for i, v := range want {
			if inverse {
				v /= count
			}
			if !(cmplx.Abs(dst[i]-v) <= 1e-9*math.Max(1, cmplx.Abs(v))) {
				t.Fatalf("frequency %d got %v want %v", i, dst[i], v)
			}
		}
		if data[0] != 3i || data[count+1] != -3i {
			t.Fatal("out-of-bounds write")
		}
	}
}
func Measure___inverseFastFourierTransform_AVX_FMA(b *testing.B) {
	src, dst := series(), make([]complex128, count)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		__inverseFastFourierTransform_AVX_FMA(dst, src)
	}
}
