//go:build arm64 || plan9_record

package f64

import (
	"fmt"
	"math"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(dst, s []float64) []float64

// refCum groups like the original: the first element is copied; then a block
// (s0,s1,s2,s3) after the carry c gives c*s0, d = c*(s0*s1), d*s2, d*(s2*s3).
// The last n-1 mod 4 elements are multiplied one by one.
func refCum(dst, s []float64) {
	n := min(len(dst), len(s))
	if n == 0 {
		return
	}
	s = append([]float64(nil), s[:n]...)
	c, i := s[0], 1
	dst[0] = c
	for ; i+4 <= n; i += 4 {
		d := c * (s[i] * s[i+1])
		dst[i], dst[i+1] = c*s[i], d
		c = d * (s[i+2] * s[i+3])
		dst[i+2], dst[i+3] = d*s[i+2], c
	}
	for ; i < n; i++ {
		c *= s[i]
		dst[i] = c
	}
}

// portCum is the documented loop.
func portCum(dst, s []float64) []float64 {
	if len(s) == 0 {
		return dst
	}
	dst = dst[:len(s)]
	v := s[0]
	dst[0] = v
	for i := 1; i < len(s); i++ {
		v *= s[i]
		dst[i] = v
	}
	return dst
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		check := func(group string, dst, s []float64) {
			t.Helper()
			want := append([]float64(nil), dst...)
			refCum(want, s)
			c := rec.Case(im.Name, group, s)
			got := im.Fn(dst, s)
			if n := min(len(dst), len(s)); len(got) != n || cap(got) != cap(dst) || unsafe.SliceData(got) != unsafe.SliceData(dst) {
				t.Fatalf("%s %s: result has len %d cap %d, want %d %d", im.Name, group, len(got), cap(got), n, cap(dst))
			}
			if d := golden.Diff(dst, want); d != "" {
				t.Fatalf("%s %s len(dst)=%d len(s)=%d: %s", im.Name, group, len(dst), len(s), d)
			}
			c.Out(dst, len(got), cap(got))
		}
		for _, n := range golden.Lens(40, 127, 128, 129, 130, 500) {
			for k := 0; k < 8; k++ {
				nd, ns := n, n
				switch k {
				case 4, 5:
					nd += 1 + n%7
				case 6, 7:
					ns += 1 + n%7
				}
				dst, s := golden.Place[float64](k, nd), golden.Place[float64](k/2, ns)
				golden.FillF64(rng, dst, false)
				golden.FillF64(rng, s, false)
				for i := range s { // magnitudes in [0.5, 2) keep long products in range
					s[i] = math.Float64frombits(math.Float64bits(s[i])&^(0x7ff<<52) | uint64(1022+rng.IntN(2))<<52)
				}
				if k == 3 && n > 0 { // a NaN or an infinity in one place reaches everything after it
					golden.FillF64(rng, s[rng.IntN(n):][:1], true)
				}
				check(fmt.Sprint("n", n), dst[:nd:nd], s)
			}
		}
		// Capacity beyond the length, and signed zeros.
		for n := 1; n < 10; n++ {
			dst, s := golden.Buf[float64](n+5), golden.Buf[float64](n)
			golden.FillF64(rng, dst, false)
			for i := range s {
				s[i] = math.Copysign(0, -1)
			}
			check("zero", dst[:n], s)
		}
		// A finite result of the documented loop becomes infinite: the two
		// equal elements are multiplied first.
		s := []float64{1e-300, 1e200, 1e200, 1, 1, 1, 1, 1}
		if v := portCum(make([]float64, len(s)), s)[2]; math.IsInf(v, 0) {
			t.Fatalf("the documented loop overflows: %v", v)
		}
		dst := golden.Buf[float64](len(s))
		clear(dst)
		if check("overflow", dst, s); !math.IsInf(dst[2], 1) {
			t.Fatalf("%s: got %v want +Inf", im.Name, dst[2])
		}
		// dst and s may be the same slice.
		for _, n := range []int{1, 2, 5, 8, 23, 77} {
			s := golden.Place[float64](n, n)
			golden.FillF64(rng, s, false)
			want := make([]float64, n)
			refCum(want, s)
			c := rec.Case(im.Name, "alias", s)
			im.Fn(s, s)
			if d := golden.Diff(s, want); d != "" {
				t.Fatalf("%s alias n=%d: %s", im.Name, n, d)
			}
			c.Out(s)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{3, 16, 100, 1024, 16384} {
		dst, s := make([]float64, n), make([]float64, n)
		for i := range s {
			s[i] = 1 + float64(i%5-2)/1024
		}
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, 8*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(dst, s)
			}
		})
		golden.Ref(b, "go", label, 8*n, func(N int) {
			for i := 0; i < N; i++ {
				portCum(dst, s)
			}
		})
	}
}
