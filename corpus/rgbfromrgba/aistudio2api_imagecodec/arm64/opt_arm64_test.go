package imagecodec

import (
	"fmt"
	"testing"

	"plan9asm/internal/check"
	upstream "plan9asm/corpus/rgbfromrgba/aistudio2api_imagecodec/arm64/upstream"
)

type optFn = func(dst, src *byte, n int)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialRgbFromRGBA)},
	{Name: "opt", Fn: rgbFromRGBA},
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for n := 0; n <= 200; n += 8 {
			for k := 0; k < 6; k++ {
				src := check.Place[byte](k, 4*n+1)[:4*n]
				dst := check.Place[byte](k+1, 3*n+8) // n is a multiple of 8; 8 bytes after 3n are the caller's
				if k >= 4 {
					src = check.Off[byte](2*k-5, 4*n+1)[:4*n] // not aligned
				}
				check.Fill(rng, src)
				check.Fill(rng, dst)
				want := append([]byte(nil), dst...)
				for i := 0; i < n; i++ {
					copy(want[3*i:3*i+3], src[4*i:])
				}
				c := rec.Case(im.Name, fmt.Sprint("n", n), src, dst)
				im.Fn(&dst[0], &src[:1][0], n)
				if d := check.Diff(dst, want); d != "" {
					t.Fatalf("%s n=%d k=%d: %s", im.Name, n, k, d)
				}
				c.Out(dst)
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	for _, n := range []int{8, 64, 1024} {
		src, dst := make([]byte, 4*n), make([]byte, 3*n+8)
		check.Fill(check.NewRand(2), src)
		check.Bench(b, impls, fmt.Sprint("n=", n), 4*n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(&dst[0], &src[0], n)
			}
		})
	}
}
