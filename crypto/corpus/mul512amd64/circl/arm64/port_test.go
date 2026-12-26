//go:build arm64 || plan9_record

// Origin: the plain Go code from cloudflare/circl, dh/csidh/fp511_generic.go (BSD-3-Clause).

package csidh

import (
	"fmt"
	"math/big"
	"math/bits"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(a, b *fp, c uint64)

// refMul returns b*c mod 2^512.
func refMul(b []uint64, c uint64) []uint64 {
	v := portInt(b)
	return portSet(8, v.Mul(v, new(big.Int).SetUint64(c)))
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for i := 0; i < 1200; i++ {
			w, m := portRand(rng, 8, i%2 == 1), portRand(rng, 1, i%4 >= 2)[0]
			if i%8 == 4 { // m*w = 2^512 - v with a small v: all words but the lowest are ones
				m = rng.Uint64()>>1 | 1<<62
				v := portPow(512)
				w = portSet(8, v.Div(v, new(big.Int).SetUint64(m)))
			}
			b := portCopy(i+1, w)
			res := refMul(b, m)
			a := golden.Place[uint64](i, 8)
			c := rec.Case(im.Name, fmt.Sprint("i", i/50), b, m)
			im.Fn(portArr[fp](a), portArr[fp](b), m)
			if d := golden.Diff(a, res); d != "" {
				t.Fatalf("%s i=%d %x * %x: %s", im.Name, i, b, m, d)
			}
			c.Out(a)
			if im.Fn(portArr[fp](b), portArr[fp](b), m); golden.Diff(b, res) != "" {
				t.Fatalf("%s i=%d: another result if it replaces the operand", im.Name, i)
			}
		}
	})
}

// Copyright (c) 2019 Cloudflare. All rights reserved. BSD-3-Clause, see the LICENSE of cloudflare/circl.
// This is mul512Generic, which circl uses on machines without assembly.
func portGo(r, m1 *fp, m2 uint64) {
	var c, h, l uint64

	c, r[0] = bits.Mul64(m2, m1[0])

	h, l = bits.Mul64(m2, m1[1])
	r[1], c = bits.Add64(l, c, 0)
	c = h + c

	h, l = bits.Mul64(m2, m1[2])
	r[2], c = bits.Add64(l, c, 0)
	c = h + c

	h, l = bits.Mul64(m2, m1[3])
	r[3], c = bits.Add64(l, c, 0)
	c = h + c

	h, l = bits.Mul64(m2, m1[4])
	r[4], c = bits.Add64(l, c, 0)
	c = h + c

	h, l = bits.Mul64(m2, m1[5])
	r[5], c = bits.Add64(l, c, 0)
	c = h + c

	h, l = bits.Mul64(m2, m1[6])
	r[6], c = bits.Add64(l, c, 0)
	c = h + c

	_, l = bits.Mul64(m2, m1[7])
	r[7], _ = bits.Add64(l, c, 0)
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	var x, z fp
	copy(x[:], portRand(rng, 8, false))
	golden.Bench(b, impls, "chained", 64, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x, &x, 0x123456789abcdef1)
		}
	})
	golden.Ref(b, "go", "chained", 64, func(N int) {
		for i := 0; i < N; i++ {
			portGo(&x, &x, 0x123456789abcdef1)
		}
	})
	golden.Bench(b, impls, "stream", 64, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&z, &x, 0x123456789abcdef1)
		}
	})
	golden.Ref(b, "go", "stream", 64, func(N int) {
		for i := 0; i < N; i++ {
			portGo(&z, &x, 0x123456789abcdef1)
		}
	})
}
