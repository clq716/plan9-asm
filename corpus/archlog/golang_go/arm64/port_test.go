//go:build arm64 || plan9_record

// Origin: refLog from golang/go, src/math/log.go (BSD-3-Clause).

package math

import (
	"fmt"
	"math"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(x float64) float64

// refLog is the generic log of the Go standard library (src/math/log.go), with
// every product converted so that no compiler fuses it with a sum.
func refLog(x float64) float64 {
	switch {
	case x < 0 || math.IsNaN(x) && math.Signbit(x):
		return math.NaN()
	case math.IsNaN(x) || math.IsInf(x, 1):
		return x
	case x == 0:
		return math.Inf(-1)
	}
	return refLogParts(math.Frexp(x))
}

func refLogParts(f1 float64, ki int) float64 {
	const (
		Ln2Hi = 6.93147180369123816490e-01
		Ln2Lo = 1.90821492927058770002e-10
		L1    = 6.666666666666735130e-01
		L2    = 3.999999999940941908e-01
		L3    = 2.857142874366239149e-01
		L4    = 2.222219843214978396e-01
		L5    = 1.818357216161805012e-01
		L6    = 1.531383769920937332e-01
		L7    = 1.479819860511658591e-01
	)
	if f1 <= math.Sqrt2/2 { // the library has "<", which only matters for this one fraction
		f1 *= 2
		ki--
	}
	f := f1 - 1
	k := float64(ki)
	s := f / (2 + f)
	s2 := float64(s * s)
	s4 := float64(s2 * s2)
	t1 := float64(s2 * (L1 + float64(s4*(L3+float64(s4*(L5+float64(s4*L7)))))))
	t2 := float64(s4 * (L2 + float64(s4*(L4+float64(s4*L6)))))
	R := t1 + t2
	hfsq := float64(float64(0.5*f) * f)
	return float64(k*Ln2Hi) - ((hfsq - (float64(s*(hfsq+R)) + float64(k*Ln2Lo))) - f)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		check := func(group string, x float64) {
			t.Helper()
			if x > 0 && x < 0x1p-1022 { // differs between the machines
				if got, want := im.Fn(x), portSubnormal(x); got != want {
					t.Fatalf("%s: log(%v) = %v want %v", im.Name, x, got, want)
				}
				return
			}
			want := refLog(x)
			c := rec.Case(im.Name, group, x)
			got := im.Fn(x)
			if math.Float64bits(got) != math.Float64bits(want) { // also the payload of a NaN
				t.Fatalf("%s: log(%v = %#x) = %v want %v", im.Name, x, math.Float64bits(x), got, want)
			}
			c.Out(got, math.Float64bits(got))
			// the reference itself against the standard library
			if std := math.Log(x); x >= 0x1p-1022 && x <= math.MaxFloat64 && math.Abs(got-std) > 4e-16*math.Abs(std) {
				t.Fatalf("log(%v) = %v is far from %v", x, got, std)
			}
		}
		x := make([]float64, 200)
		for i := 0; i < 10; i++ {
			golden.FillF64(rng, x, true)
			for j, v := range x {
				if j%2 == 0 {
					v = math.Abs(v)
				}
				if j%4 == 2 { // all exponents
					v = math.Float64frombits(rng.Uint64() >> 1)
				}
				check(fmt.Sprint("random", i), v)
			}
		}
		// around the points where the exponent of the reduced argument changes
		// and at the ends of the range
		for _, v := range []float64{0, 0x1p-1022, 0x1p-1074, 1, 0.5, 2, math.Sqrt2 / 2, math.Sqrt2, math.Sqrt2 * 0x1p-1022, math.MaxFloat64, math.Inf(1), math.Inf(-1), math.Copysign(0, -1), math.NaN(), -math.NaN()} {
			for d := -5; d <= 5; d++ {
				check("near", math.Float64frombits(math.Float64bits(v)+uint64(d)))
			}
		}
		for i := 0; i < 60; i++ { // subnormal numbers of every size
			check("subnormal", math.Float64frombits((rng.Uint64()|1<<63)>>(12+i%52)))
		}
	})
}

var portSink float64

func BenchmarkPort(b *testing.B) {
	x := make([]float64, 256)
	rng := golden.NewRand(1)
	for i := range x {
		x[i] = golden.Between(rng, 0, 100)
	}
	golden.Bench(b, impls, "call", 0, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			portSink += fn(x[i&255])
		}
	})
	golden.Ref(b, "go", "call", 0, func(N int) {
		for i := 0; i < N; i++ {
			portSink += refLog(x[i&255])
		}
	})
	golden.Ref(b, "std", "call", 0, func(N int) {
		for i := 0; i < N; i++ {
			portSink += math.Log(x[i&255])
		}
	})
	// each argument depends on the previous result
	golden.Bench(b, impls, "chain", 0, func(fn portFn, N int) {
		v := 1.0
		for i := 0; i < N; i++ {
			v = fn(v + x[i&255])
			v = math.Abs(v)
		}
		portSink += v
	})
	golden.Ref(b, "go", "chain", 0, func(N int) {
		v := 1.0
		for i := 0; i < N; i++ {
			v = math.Abs(refLog(v + x[i&255]))
		}
		portSink += v
	})
	golden.Ref(b, "std", "chain", 0, func(N int) {
		v := 1.0
		for i := 0; i < N; i++ {
			v = math.Abs(math.Log(v + x[i&255]))
		}
		portSink += v
	})
}
