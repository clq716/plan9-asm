package guard

import (
	"fmt"
	"testing"

	"plan9asm/internal/check"
	upstream "plan9asm/corpus/scorest/magpie_guard_1bdd76fb/arm64/upstream"
)

type optFn = func(q, kt *float32, np int, out *float32)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialScoresT)},
	{Name: "opt", Fn: scoresT},
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for np := 0; np <= 272; np += 16 {
			for k := 0; k < 3; k++ {
				q := check.Place[float32](k, 32)
				kt := check.Place[float32](k+1, 32*np+1)[:32*np] // +1: &kt[0] exists for np = 0
				out := check.Place[float32](k, np+1)[:np]
				check.FillF32(rng, q, k == 2)
				check.FillF32(rng, kt, k == 2)
				check.FillF32(rng, out, false)
				c := rec.Case(im.Name, fmt.Sprint("np", np), q, kt)
				im.Fn(&q[0], &kt[:1][0], np, &out[:1][0])
				if k < 2 { // without NaN: an independent check of the order of the sums
					for u := range out {
						s, sure := float32(0), true
						for i := range q {
							var ok bool
							s, ok = fma32(q[i], kt[i*np+u], s)
							sure = sure && ok
						}
						if sure && out[u] != s {
							t.Fatalf("%s np=%d k=%d: out[%d] = %v, want %v", im.Name, np, k, u, out[u], s)
						}
					}
				}
				c.Out(out)
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	for _, np := range []int{16, 80, 128, 512} {
		q, kt, out := make([]float32, 32), make([]float32, 32*np), make([]float32, np)
		check.FillF32(check.NewRand(2), q, false)
		check.FillF32(check.NewRand(3), kt, false)
		check.Bench(b, impls, fmt.Sprint("np=", np), 4*32*np, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(&q[0], &kt[0], np, &out[0])
			}
		})
	}
}
