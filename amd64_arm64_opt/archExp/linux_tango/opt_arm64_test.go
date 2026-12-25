package math

import (
	"math"
	"testing"

	upstream "plan9asm/amd64_arm64_opt/archExp/linux_tango/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(x float64) float64

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialArchExp)},
	{Name: "opt", Fn: archExp},
}

// edges are the special values and every threshold of both code paths, with
// their neighbours.
func edges() []float64 {
	var xs []float64
	add := func(x float64) {
		xs = append(xs, x, -x, math.Nextafter(x, math.Inf(1)), math.Nextafter(x, math.Inf(-1)),
			-math.Nextafter(x, math.Inf(1)), -math.Nextafter(x, math.Inf(-1)))
	}
	for _, x := range []float64{0, 0x1p-28, 512, 7.09782712893383973096e+02, 7.45133219101941108420e+02,
		708.3964185322641, 708.4, 709.08956571282405, 1, 0.5, 0x1p-1074, 0x1p-1022, math.MaxFloat64, math.Inf(1)} {
		add(x)
	}
	// k = Log2e*x +- 0.5 close to an integer: x near (m + 1/2)*ln2
	for m := -1080; m <= 1030; m += 7 {
		add((float64(m) + 0.5) * math.Ln2)
		add(float64(m) * math.Ln2)
	}
	for _, b := range []uint64{0x7ff8000000000000, 0x7ff0000000000001, 0x7ff4000000000000, 0xfff8000000000000, 0x7fffffffffffffff} {
		xs = append(xs, math.Float64frombits(b)) // NaN payloads come back unchanged
	}
	return xs
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		run := func(group string, xs []float64) {
			c := rec.Case(im.Name, group, xs)
			ys := make([]uint64, len(xs))
			for i, x := range xs {
				ys[i] = math.Float64bits(im.Fn(x))
			}
			c.Out(ys)
		}
		run("edges", edges())
		xs := make([]float64, 40000)
		for i := range xs {
			xs[i] = check.Between(rng, -760, 760)
		}
		run("uniform", xs)
		for i := range xs {
			xs[i] = check.Between(rng, -1, 1) * math.Ldexp(1, rng.IntN(40)-30) // around the 2^-28 limit
		}
		run("small", xs)
		for i := range xs {
			xs[i] = math.Float64frombits(rng.Uint64()) // any bits: NaN, infinities, subnormals
		}
		run("bits", xs)
	})
}

var sink float64

func BenchmarkOpt(b *testing.B) {
	check.Bench(b, impls, "1.875", 8, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			sink += fn(1.875)
		}
	})
	xs := make([]float64, 256)
	rng := check.NewRand(2)
	for i := range xs {
		xs[i] = check.Between(rng, -20, 20)
	}
	check.Bench(b, impls, "mixed", 8, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			sink += fn(xs[i&255])
		}
	})
	check.Bench(b, impls, "chained", 8, func(fn optFn, N int) {
		x := 0.5
		for i := 0; i < N; i++ {
			x = fn(x) - 1.2 // stays in about [-0.9, 1]
		}
		sink += x
	})
}
