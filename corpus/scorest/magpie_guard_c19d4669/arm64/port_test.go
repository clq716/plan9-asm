//go:build arm64 || plan9_record

package guard

import (
	"fmt"
	"math"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(q, kt *float32, np int, out *float32)

func refScores(q, kt []float32, np int, out []float32) {
	for u := range out {
		s := float32(0)
		for i, v := range q {
			s += float32(v * kt[i*np+u])
		}
		out[u] = s
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, np := range []int{0, 16, 32, 48, 64, 80, 96, 112, 128, 144, 160, 1008, 1024, 1040, 1264, 1280, 1296} {
			for k := 0; k < 10; k++ {
				if np > 160 && k > 0 && k < 8 && k != 5 {
					continue
				}
				q, kt, out := golden.Place[float32](k, 32), golden.Place[float32](k, 32*np), golden.Place[float32](k+1, np)
				golden.FillF32(rng, q, k == 6)
				golden.FillF32(rng, kt, k == 7)
				if k == 5 { // sums of -0 are +0
					for i := range kt {
						kt[i] = -min(q[i/max(np, 1)], 0) * 0
					}
				}
				if k >= 8 { // one special value per sum, so that not every result is NaN
					v := golden.Buf[float32](np)
					golden.FillF32(rng, v, true)
					for u, x := range v {
						kt[rng.IntN(32)*np+u] = x
						if k == 9 { // two large terms: infinite, or finite if they cancel
							i := rng.IntN(31)
							kt[i*np+u] = float32(1-2*(u&1)) * math.MaxFloat32
							kt[(i+1)*np+u] = float32(1-u&2) * math.MaxFloat32
						}
					}
				}
				want := make([]float32, np)
				refScores(q, kt, np, want)
				if np == 0 { // pointers to something that must not be touched
					kt, out = golden.Place[float32](k, 1), golden.Place[float32](k, 1)
					kt[0], out[0] = 1, 2
					want = []float32{2}
				}
				c := rec.Case(im.Name, fmt.Sprint("np", np), q, kt, np, out)
				im.Fn(&q[0], &kt[0], np, &out[0])
				if d := golden.Diff(out, want); d != "" {
					t.Fatalf("%s np=%d k=%d: %s", im.Name, np, k, d)
				}
				c.Out(out)
			}
		}
	})
}

func portGo(q, kt []float32, np int, out []float32) {
	clear(out)
	for i, v := range q {
		row := kt[i*np : i*np+np][:len(out)]
		for u, x := range row {
			out[u] += v * x
		}
	}
}

func BenchmarkPort(b *testing.B) {
	for _, np := range []int{16, 32, 48, 128, 1024, 2000} {
		q, kt, out := make([]float32, 32), make([]float32, 32*np), make([]float32, np)
		rng := golden.NewRand(1)
		golden.FillF32(rng, q, false)
		golden.FillF32(rng, kt, false)
		label := fmt.Sprint("np=", np)
		golden.Bench(b, impls, label, 4*len(kt), func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(&q[0], &kt[0], np, &out[0])
			}
		})
		golden.Ref(b, "go", label, 4*len(kt), func(N int) {
			for i := 0; i < N; i++ {
				portGo(q, kt, np, out)
			}
		})
	}
}
