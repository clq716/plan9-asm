//go:build arm64 || plan9_record

package gorgonia

import (
	"math"
	"math/big"
	"runtime"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(a, b int) (q, r int)

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		check := func(group string, a, b int) {
			t.Helper()
			bq, br := new(big.Int).QuoRem(big.NewInt(int64(a)), big.NewInt(int64(b)), new(big.Int))
			c := rec.Case(im.Name, group, a, b)
			q, r := im.Fn(a, b)
			if q != int(new(big.Int).And(bq, new(big.Int).SetUint64(math.MaxUint64)).Uint64()) || r != int(br.Int64()) {
				t.Fatalf("%s: divmod(%d, %d) = %d, %d want %v, %v", im.Name, a, b, q, r, bq, br)
			}
			c.Out(q, r)
		}
		edge := []int{1, -1, 2, -2, 3, -7, 10, 32, 1<<32 - 1, 1 << 34, math.MaxInt - 1, math.MaxInt, math.MinInt + 1, math.MinInt}
		for _, a := range append(edge, 0) {
			for _, b := range edge {
				check("edge", a, b)
			}
		}
		for i := 0; i < 400; i++ { // operands of all sizes
			check("random", int(rng.Uint64())>>rng.IntN(64), int(rng.Uint64())>>rng.IntN(63)|1)
		}
	})
}

// TestPortZero checks that a division by zero is the same recoverable panic that
// the Go operator raises.
func TestPortZero(t *testing.T) {
	rec := golden.Open(t, "zero")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for _, a := range []int{0, 1, -5, math.MinInt} {
			c := rec.Case(im.Name, "zero", a)
			msg := func() (s string) {
				defer func() {
					e, ok := recover().(runtime.Error)
					if !ok {
						t.Fatalf("%s: divmod(%d, 0) raises no runtime error", im.Name, a)
					}
					s = e.Error()
				}()
				im.Fn(a, 0)
				return "no panic"
			}()
			if msg != "runtime error: integer divide by zero" {
				t.Fatalf("%s: divmod(%d, 0): %s", im.Name, a, msg)
			}
			c.Out(msg)
		}
	})
}

var portSink int

// portDivmod multiplies back, because Go 1.26 divides twice for a / b, a % b.
func portDivmod(a, b int) (int, int) {
	q := a / b
	return q, a - q*b
}

func BenchmarkPort(b *testing.B) {
	d := [4]int{17, 1000003, -9, 1 << 40}
	golden.Bench(b, impls, "call", 0, func(fn portFn, N int) {
		sum := 0
		for i := 0; i < N; i++ {
			q, r := fn(i-282, d[i&3])
			sum += q + r
		}
		portSink += sum
	})
	golden.Ref(b, "go", "call", 0, func(N int) {
		sum := 0
		for i := 0; i < N; i++ {
			q, r := portDivmod(i-282, d[i&3])
			sum += q + r
		}
		portSink += sum
	})
}
