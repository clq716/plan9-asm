//go:build arm64 || plan9_record

// Origin: refHypot from golang/go, src/math/hypot.go (BSD-3-Clause).

package math

import (
	"fmt"
	"math"
	"math/big"
	"math/rand/v2"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(p, q float64) float64

// refHypot is the generic Go code of package math without fused operations.
func refHypot(p, q float64) float64 {
	p, q = math.Abs(p), math.Abs(q)
	switch {
	case math.IsInf(p, 1) || math.IsInf(q, 1):
		return math.Inf(1)
	case math.IsNaN(p) || math.IsNaN(q):
		return math.NaN()
	}
	if p < q {
		p, q = q, p
	}
	if p == 0 {
		return 0
	}
	q = q / p
	return p * math.Sqrt(1+float64(q*q))
}

var portSpecial = []float64{0, math.Copysign(0, -1), 1, -1, math.Inf(1), math.Inf(-1), math.NaN(),
	math.Float64frombits(0xfff8000000000123), math.Float64frombits(0x7ff0000000000001), // a signalling NaN
	math.MaxFloat64, -math.MaxFloat64, math.SmallestNonzeroFloat64, -math.SmallestNonzeroFloat64, 0x1p-1022, 3, -4, 0x1p-1022 - 0x1p-1074}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		check := func(group string, p, q float64) {
			t.Helper()
			want := refHypot(p, q)
			c := rec.Case(im.Name, group, p, q)
			got := im.Fn(p, q)
			// The NaN has to be math.NaN() with the same payload.
			if math.Float64bits(got) != math.Float64bits(want) {
				t.Fatalf("%s(%v, %v): got %v want %v", im.Name, p, q, got, want)
			}
			c.Out(got, math.Float64bits(got))
		}
		for i, p := range portSpecial {
			for _, q := range portSpecial {
				check(fmt.Sprint("special", i), p, q)
			}
		}
		rng := golden.NewRand(1)
		for i := 0; i < 2000; i++ {
			p := math.Float64frombits(rng.Uint64())
			q := math.Float64frombits(rng.Uint64())
			switch i % 8 {
			case 0, 1, 2, 3, 4: // the smaller argument matters
				e := rng.IntN(56) - 28
				p = math.Ldexp(1+rng.Float64(), rng.IntN(1900)-950)
				q = math.Ldexp(math.Copysign(p, 0.5-rng.Float64())*(0.5+rng.Float64()), e)
			case 5: // subnormal
				p, q = float64(rng.IntN(1000))*math.SmallestNonzeroFloat64, float64(rng.IntN(1<<40))*math.SmallestNonzeroFloat64
			case 6: // close to overflow
				p, q = math.MaxFloat64*(0.6+float64(0.2*rng.Float64())), -math.MaxFloat64*(0.6+float64(0.2*rng.Float64()))
			}
			check(fmt.Sprint("random", i%8), p, q)
		}
	})
}

// TestPortExact compares the reference with the exact value.
func TestPortExact(t *testing.T) {
	rng := golden.NewRand(2)
	for range 300 {
		p := math.Ldexp(1+rng.Float64(), rng.IntN(1900)-950)
		q := math.Ldexp(p*(0.5+rng.Float64()), rng.IntN(40)-20)
		x, y := new(big.Float).SetPrec(200).SetFloat64(p), new(big.Float).SetPrec(200).SetFloat64(q)
		x.Add(x.Mul(x, x), y.Mul(y, y))
		want, _ := x.Sqrt(x).Float64()
		if got := refHypot(p, q); math.Abs(got-want) > 0x1p-51*want {
			t.Fatalf("refHypot(%v, %v) = %v, exact %v", p, q, got, want)
		}
	}
}

var portSink float64

func BenchmarkPort(b *testing.B) {
	for _, label := range []string{"random", "latency"} {
		var d [4096]float64
		rng := rand.New(rand.NewPCG(1, 2))
		for i := range d {
			d[i] = 100 * (rng.Float64() - 0.5)
		}
		chain := 0.0
		if label == "latency" { // each call depends on the result of the previous one
			chain = 1
		}
		golden.Bench(b, impls, label, 0, func(fn portFn, N int) {
			s := 0.0
			for i := 0; i < N; i++ {
				s = fn(d[i&4095]+s*chain*0x1p-60, d[(i+1)&4095])
			}
			portSink += s
		})
		golden.Ref(b, "go", label, 0, func(N int) {
			s := 0.0
			for i := 0; i < N; i++ {
				s = refHypot(d[i&4095]+s*chain*0x1p-60, d[(i+1)&4095])
			}
			portSink += s
		})
		golden.Ref(b, "std", label, 0, func(N int) {
			s := 0.0
			for i := 0; i < N; i++ {
				s = math.Hypot(d[i&4095]+s*chain*0x1p-60, d[(i+1)&4095])
			}
			portSink += s
		})
	}
}
