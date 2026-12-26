//go:build arm64 || plan9_record

package f64

import (
	"fmt"
	"slices"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(dst, x, y []float64) []float64

// refDiv is the documented loop.
func refDiv(dst, x, y []float64) []float64 {
	n := min(len(dst), len(x), len(y))
	for i := range n {
		dst[i] = x[i] / y[i]
	}
	return dst[:n]
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		check := func(group string, dst, x, y []float64) {
			t.Helper()
			all := dst[:cap(dst)] // the spare capacity must stay untouched
			want := slices.Clone(all)
			wantRet := refDiv(want[:len(dst)], x, y)
			c := rec.Case(im.Name, group, all, x, y)
			ret := im.Fn(dst, x, y)
			if d := golden.Diff(all, want); d != "" {
				t.Fatalf("%s %s len=%d,%d,%d: %s", im.Name, group, len(dst), len(x), len(y), d)
			}
			if len(ret) != len(wantRet) || cap(ret) != cap(dst) || unsafe.SliceData(ret) != unsafe.SliceData(dst) {
				t.Fatalf("%s %s: wrong result header, len %d cap %d, want %d %d", im.Name, group, len(ret), cap(ret), len(wantRet), cap(dst))
			}
			c.Out(all, len(ret), cap(ret))
		}
		aliased := func(group string, dst, x, y []float64) {
			t.Helper()
			want := slices.Clone(dst)
			refDiv(want, slices.Clone(x), slices.Clone(y))
			c := rec.Case(im.Name, group, dst, x, y)
			im.Fn(dst, x, y)
			if d := golden.Diff(dst, want); d != "" {
				t.Fatalf("%s %s n=%d: %s", im.Name, group, len(dst), d)
			}
			c.Out(dst)
		}
		for _, n := range golden.Lens(100, 255, 256, 257, 1000) {
			for k := 0; k < 8; k++ {
				nd, nx, ny := n, n, n // the shortest slice counts
				switch k {
				case 2, 3:
					nd, nx = nd+1+n%5, nx+1+n%7
				case 4, 5:
					nd, ny = nd+1+n%7, ny+1+n%5
				case 6, 7:
					nx, ny = nx+1+n%5, ny+1+n%7
				}
				dst, x, y := golden.Place[float64](k, nd), golden.Place[float64](k/2, nx), golden.Place[float64](k/4, ny)
				golden.FillF64(rng, dst, k%4 == 3)
				if k == 5 || k == 6 { // capacity larger than the length
					dst = dst[:max(nd-3, 0)]
				}
				golden.FillF64(rng, x, k%4 == 3)
				golden.FillF64(rng, y, k%4 == 3)
				check(fmt.Sprint("n", n), dst, x, y)
			}
		}
		// Distances to a 16-byte boundary, some originals align one operand first.
		for off := 0; off < 16; off++ {
			for _, n := range []int{1, 2, 3, 4, 5, 19, 50} {
				dst, x, y := golden.Off[float64](off%4*8, n), golden.Off[float64](off/4*8, n), golden.Off[float64](off*3%8*8, n)
				golden.FillF64(rng, dst, false)
				golden.FillF64(rng, x, false)
				golden.FillF64(rng, y, false)
				check(fmt.Sprint("off", off), dst, x, y)
			}
		}
		// The output may be the same slice as an input.
		for _, n := range []int{1, 2, 7, 8, 40, 77} {
			for k, name := range []string{"dst is x", "dst is y", "all the same"} {
				v, w := golden.Place[float64](n+k, n), golden.Place[float64](n+k+1, n)
				golden.FillF64(rng, v, false)
				golden.FillF64(rng, w, false)
				switch k {
				case 0:
					aliased(name, v, v, w)
				case 1:
					aliased(name, v, w, v)
				case 2:
					aliased(name, v, v, v)
				}
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{3, 7, 8, 11, 15, 19, 50, 1024, 32768} {
		x, y, dst := make([]float64, n), make([]float64, n), make([]float64, n)
		golden.FillF64(golden.NewRand(1), x, false)
		golden.FillF64(golden.NewRand(2), y, false)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, 8*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(dst, x, y)
			}
		})
		golden.Ref(b, "go", label, 8*n, func(N int) {
			for i := 0; i < N; i++ {
				refDiv(dst, x, y)
			}
		})
	}
}
