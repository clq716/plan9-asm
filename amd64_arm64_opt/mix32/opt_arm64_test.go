package guard

import (
	"fmt"
	"testing"

	"plan9asm/amd64_arm64_opt/internal/check"
	upstream "plan9asm/amd64_arm64_opt/mix32/upstream"
)

type optFn = func(c, p, v *float32, n int)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialMix32)},
	{Name: "opt", Fn: mix32},
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for _, n := range check.Lens(20, 31, 32, 33, 100) {
			for k := 0; k < 3; k++ {
				c := check.Place[float32](k, 32)
				p := check.Place[float32](k+1, n+1)[:n] // +1: &p[0] exists for n = 0
				v := check.Place[float32](k, 32*n+1)[:32*n]
				check.FillF32(rng, c, k == 2)
				check.FillF32(rng, p, k == 2)
				check.FillF32(rng, v, k == 2)
				want := append([]float32(nil), c...)
				sure := make([]bool, 32)
				for i := range want {
					sure[i] = true
					for u := range p {
						var ok bool
						want[i], ok = fma32(p[u], v[32*u+i], want[i])
						sure[i] = sure[i] && ok
					}
				}
				cs := rec.Case(im.Name, fmt.Sprint("n", n), c, p, v)
				im.Fn(&c[0], &p[:1][0], &v[:1][0], n)
				if k < 2 { // without NaN: an independent check of the order of the sums
					for i := range c {
						if sure[i] && c[i] != want[i] {
							t.Fatalf("%s n=%d k=%d: c[%d] = %v, want %v", im.Name, n, k, i, c[i], want[i])
						}
					}
				}
				cs.Out(c)
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	for _, n := range []int{7, 32, 128, 512} {
		c, p, v := make([]float32, 32), make([]float32, n), make([]float32, 32*n)
		check.FillF32(check.NewRand(2), p, false)
		check.FillF32(check.NewRand(3), v, false)
		check.Bench(b, impls, fmt.Sprint("n=", n), 4*32*n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(&c[0], &p[0], &v[0], n)
			}
		})
	}
}
