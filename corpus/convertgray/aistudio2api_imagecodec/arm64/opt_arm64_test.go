package imagecodec

import (
	"fmt"
	"testing"

	upstream "plan9asm/corpus/convertgray/aistudio2api_imagecodec/arm64/upstream"
	"plan9asm/internal/check"
)

type optFn = func(dst *float64, src *byte, n int)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialConvertGray)},
	{Name: "opt", Fn: convertGray},
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for _, n := range check.Lens(40, 63, 64, 65, 255, 256, 257, 1000) {
			for k := 0; k < 4; k++ {
				src := check.Place[byte](k, n)
				dst := check.Place[float64](k+1, 4*n) // garbage outside the pixels must stay
				check.Fill(rng, src)
				if k == 2 {
					for i := range src {
						src[i] = 0xff
					}
				}
				c := rec.Case(im.Name, fmt.Sprint("n", n), src)
				pd, ps := (*float64)(nil), (*byte)(nil)
				if n > 0 {
					pd, ps = &dst[0], &src[0]
				}
				im.Fn(pd, ps, n)
				for i := range dst {
					if want := float64(uint16(src[i/4]) * 0x101); dst[i] != want {
						t.Fatalf("%s n=%d k=%d: dst[%d] = %v, want %v", im.Name, n, k, i, dst[i], want)
					}
				}
				c.Out(dst)
			}
		}
		// n = 0 writes nothing
		dst := check.Buf[float64](8)
		check.FillF64(rng, dst, false)
		before := append([]float64(nil), dst...)
		src := check.Buf[byte](8)
		c := rec.Case(im.Name, "n0", dst)
		im.Fn(&dst[0], &src[0], 0)
		if check.Diff(dst, before) != "" {
			t.Fatalf("%s n=0 wrote dst", im.Name)
		}
		c.Out(dst)
	})
}

func BenchmarkOpt(b *testing.B) {
	for _, n := range []int{7, 64, 512, 4096} {
		src := make([]byte, n)
		check.Fill(check.NewRand(2), src)
		dst := make([]float64, 4*n)
		check.Bench(b, impls, fmt.Sprint("n=", n), n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(&dst[0], &src[0], n)
			}
		})
	}
}
