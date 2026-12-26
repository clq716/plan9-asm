//go:build arm64 || plan9_record

package f64

import (
	"fmt"
	"slices"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(dst, s []float64)

// refDiv is the documented loop.
func refDiv(dst, s []float64) {
	for i := range min(len(dst), len(s)) {
		dst[i] /= s[i]
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		check := func(group string, dst, s []float64) {
			t.Helper()
			want := slices.Clone(dst)
			refDiv(want, s)
			c := rec.Case(im.Name, group, dst, s)
			im.Fn(dst, s)
			if d := golden.Diff(dst, want); d != "" {
				t.Fatalf("%s %s n=%d: %s", im.Name, group, len(dst), d)
			}
			c.Out(dst)
		}
		aliased := func(group string, dst, s []float64) {
			t.Helper()
			want := slices.Clone(dst)
			refDiv(want, slices.Clone(s))
			c := rec.Case(im.Name, group, dst, s)
			im.Fn(dst, s)
			if d := golden.Diff(dst, want); d != "" {
				t.Fatalf("%s %s n=%d: %s", im.Name, group, len(dst), d)
			}
			c.Out(dst)
		}
		for _, n := range golden.Lens(100, 255, 256, 257, 1000) {
			for k := 0; k < 8; k++ {
				nd, ns := n, n // the shorter slice counts
				switch k {
				case 4, 5:
					nd += 1 + n%7
				case 6, 7:
					ns += 1 + n%7
				}
				dst, s := golden.Place[float64](k, nd), golden.Place[float64](k/2, ns)
				golden.FillF64(rng, dst, k%4 == 3)
				golden.FillF64(rng, s, k%4 == 3)
				check(fmt.Sprint("n", n), dst, s)
			}
		}
		// Distances to a 16-byte boundary, some originals align one operand first.
		for off := 0; off < 16; off++ {
			for _, n := range []int{1, 2, 3, 4, 5, 19, 50} {
				dst, s := golden.Off[float64](off%4*8, n), golden.Off[float64](off/4*8, n)
				golden.FillF64(rng, dst, false)
				golden.FillF64(rng, s, false)
				check(fmt.Sprint("off", off), dst, s)
			}
		}
		// The output may be the same slice as the input.
		for _, n := range []int{1, 2, 7, 8, 40, 77} {
			v := golden.Place[float64](n, n)
			golden.FillF64(rng, v, false)
			aliased("alias", v, v)
		}
	})
}

// BenchmarkPort measures what callers get, not the bare assembly kernel.
func BenchmarkPort(b *testing.B) {
	for _, n := range []int{3, 7, 8, 11, 15, 19, 50, 1024, 32768} {
		// Dividing by s and by its inverse in turn keeps dst in range.
		dst, s := make([]float64, n), [2][]float64{make([]float64, n), make([]float64, n)}
		golden.FillF64(golden.NewRand(1), dst, false)
		golden.FillF64(golden.NewRand(2), s[0], false)
		for i, v := range s[0] {
			s[1][i] = 1 / v
		}
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls[:1], label, 8*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(dst, s[i&1])
			}
		})
		golden.Ref(b, "go", label, 8*n, func(N int) {
			for i := 0; i < N; i++ {
				refDiv(dst, s[i&1])
			}
		})
	}
}
