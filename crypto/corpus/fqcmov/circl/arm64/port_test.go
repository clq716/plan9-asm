//go:build arm64 || plan9_record

package fourq

import (
	"fmt"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(c, a *Fq, b int)

func refMove(c, a []uint64, b int) []uint64 {
	if b != 0 {
		return a
	}
	return c
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for i := 0; i < 1000; i++ {
			n := []int{0, 1, 0, 2, 0, 1 << 32, 0, -1 << 63, 0, -1}[i%10]
			x0, y0 := portRand(rng, 4, i%3 == 0), portRand(rng, 4, i%3 == 1)
			x, y := portCopy(i, x0), portCopy(i/2, y0)
			wantX, wantY := refMove(x0, y0, n), y0
			c := rec.Case(im.Name, fmt.Sprint("i", i/50), x, y, n)
			im.Fn(portArr[Fq](x), portArr[Fq](y), n)
			if golden.Diff(x, wantX) != "" || golden.Diff(y, wantY) != "" {
				t.Fatalf("%s n=%#x: got %x, %x want %x, %x", im.Name, n, x, y, wantX, wantY)
			}
			c.Out(x)
			if im.Fn(portArr[Fq](x), portArr[Fq](x), n); golden.Diff(x, wantX) != "" {
				t.Fatalf("%s n=%#x: identical operands change", im.Name, n)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	var x, y [16]Fq
	for i := range x {
		copy(portWords(&x[i]), portRand(rng, 4, false))
		copy(portWords(&y[i]), portRand(rng, 4, false))
	}
	golden.Bench(b, impls, "chained", 32, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x[0], &y[0], int(i&1))
		}
	})
	golden.Ref(b, "go", "chained", 32, func(N int) {
		for i := 0; i < N; i++ {
			portGo(&x[0], &y[0], int(i&1))
		}
	})
	golden.Bench(b, impls, "stream", 32, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x[i&15], &y[i&15], int(i&1))
		}
	})
	golden.Ref(b, "go", "stream", 32, func(N int) {
		for i := 0; i < N; i++ {
			portGo(&x[i&15], &y[i&15], int(i&1))
		}
	})
}
