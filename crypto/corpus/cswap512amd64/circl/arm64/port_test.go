//go:build arm64 || plan9_record

// Origin: the plain Go code from cloudflare/circl, dh/csidh/fp511_generic.go (BSD-3-Clause).

package csidh

import (
	"fmt"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(x, y *fp, choice uint8)

func refSwap(x, y []uint64, choice uint8) (newX, newY []uint64) {
	if choice != 0 {
		return y, x
	}
	return x, y
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for i := 0; i < 1000; i++ {
			n := []uint8{0, 1, 1, 0, 1}[i%5]
			x0, y0 := portRand(rng, 8, i%3 == 0), portRand(rng, 8, i%3 == 1)
			x, y := portCopy(i, x0), portCopy(i/2, y0)
			wantX, wantY := refSwap(x0, y0, n)
			c := rec.Case(im.Name, fmt.Sprint("i", i/50), x, y, n)
			im.Fn(portArr[fp](x), portArr[fp](y), n)
			if golden.Diff(x, wantX) != "" || golden.Diff(y, wantY) != "" {
				t.Fatalf("%s n=%#x: got %x, %x want %x, %x", im.Name, n, x, y, wantX, wantY)
			}
			c.Out(x, y)
			if im.Fn(portArr[fp](x), portArr[fp](x), n); golden.Diff(x, wantX) != "" {
				t.Fatalf("%s n=%#x: identical operands change", im.Name, n)
			}
		}
	})
}

// TestPortMask: other values of choice are not allowed, but should mix the operands as the original does.
func TestPortMask(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(2)
		for n := 0; n < 256; n++ {
			x0, y0 := portRand(rng, 8, false), portRand(rng, 8, false)
			x, y := portCopy(n, x0), portCopy(n/2, y0)
			im.Fn(portArr[fp](x), portArr[fp](y), uint8(n))
			for i := range x {
				d := uint64(-uint32(n)) * 0x100000001 & (x0[i] ^ y0[i])
				if x[i] != x0[i]^d || y[i] != y0[i]^d {
					t.Fatalf("%s choice=%d word %d: got %x, %x", im.Name, n, i, x[i], y[i])
				}
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	var x, y [16]fp
	for i := range x {
		copy(portWords(&x[i]), portRand(rng, 8, false))
		copy(portWords(&y[i]), portRand(rng, 8, false))
	}
	golden.Bench(b, impls, "chained", 128, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x[0], &y[0], uint8(i&1))
		}
	})
	golden.Ref(b, "go", "chained", 128, func(N int) {
		for i := 0; i < N; i++ {
			portGo(&x[0], &y[0], uint8(i&1))
		}
	})
	golden.Bench(b, impls, "stream", 128, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x[i&15], &y[i&15], uint8(i&1))
		}
	})
	golden.Ref(b, "go", "stream", 128, func(N int) {
		for i := 0; i < N; i++ {
			portGo(&x[i&15], &y[i&15], uint8(i&1))
		}
	})
}
