//go:build arm64 || plan9_record

// Origin: portGeneric from FiloSottile/bigmod, nat.go (BSD-3-Clause).

package bigmod

import (
	"fmt"
	"math/big"
	"math/bits"
	"math/rand/v2"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(d []uint, a []uint, b []uint, m []uint, m0inv uint) uint

const portMask = 1<<63 - 1

// portGeneric is montgomeryLoopGeneric of filippo.io/bigmod.
//
// Copyright 2021 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license.
func portGeneric(d, a, b, m []uint, m0inv uint) (overflow uint) {
	size := len(d)
	a = a[:size]
	b = b[:size]
	m = m[:size]
	for _, ai := range a {
		hi, lo := bits.Mul(ai, b[0])
		z_lo, c := bits.Add(d[0], lo, 0)
		f := (z_lo * m0inv) & portMask
		z_hi, _ := bits.Add(0, hi, c)
		hi, lo = bits.Mul(f, m[0])
		z_lo, c = bits.Add(z_lo, lo, 0)
		z_hi, _ = bits.Add(z_hi, hi, c)
		carry := z_hi<<1 | z_lo>>63
		for j := 1; j < size; j++ {
			hi, lo := bits.Mul(ai, b[j])
			z_lo, c := bits.Add(d[j], lo, 0)
			z_hi, _ := bits.Add(0, hi, c)
			hi, lo = bits.Mul(f, m[j])
			z_lo, c = bits.Add(z_lo, lo, 0)
			z_hi, _ = bits.Add(z_hi, hi, c)
			z_lo, c = bits.Add(z_lo, carry, 0)
			z_hi, _ = bits.Add(z_hi, 0, c)
			d[j-1] = z_lo & portMask
			carry = z_hi<<1 | z_lo>>63
		}
		z := overflow + carry
		d[size-1] = z & portMask
		overflow = z >> 63
	}
	return
}

func portBig(w []uint) *big.Int {
	v := new(big.Int)
	for i := len(w) - 1; i >= 0; i-- {
		v.Lsh(v, 63).Or(v, new(big.Int).SetUint64(uint64(w[i])))
	}
	return v
}

// refLoop evaluates the definition with big integers; every limb is below 2^63.
func refLoop(d, a, b, m []uint) ([]uint, uint) {
	n := len(d)
	r := new(big.Int).Lsh(big.NewInt(1), uint(63*n))
	t := portBig(a)
	t.Mul(t, portBig(b)).Add(t, portBig(d))
	bm := portBig(m)
	f := new(big.Int).ModInverse(bm, r)
	f.Mul(f, t).Neg(f).Mod(f, r)
	t.Add(t, f.Mul(f, bm)).Rsh(t, uint(63*n))
	out := make([]uint, n)
	for i := range out {
		out[i] = uint(t.Uint64()) & portMask
		t.Rsh(t, 63)
	}
	return out, uint(t.Uint64())
}

func portInv(m0 uint) uint { // -m0^-1 mod 2^63, as in bigmod
	y := m0
	for i := 0; i < 5; i++ {
		y = y * (2 - y*m0)
	}
	return -y & portMask
}

var portLimbs = []uint{0, 1, 2, 1<<63 - 1, 1<<63 - 2, 1 << 62, 1<<62 - 1, 1<<32 - 1, 1 << 32}

func portFill(r *rand.Rand, w []uint, kind int) {
	for i := range w {
		switch kind {
		case 0:
			w[i] = uint(r.Uint64()) & portMask
		case 1:
			w[i] = portLimbs[r.IntN(len(portLimbs))]
		case 2:
			w[i] = 1<<63 - 1
		default:
			w[i] = uint(r.Uint64()) & portMask
			if r.IntN(2) == 0 {
				w[i] = portLimbs[r.IntN(len(portLimbs))]
			}
		}
	}
}

func portRun(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], r *rand.Rand, n, k int) {
	kind := k % 4
	a, b, m, d := golden.Place[uint](k, n), golden.Place[uint](k+1, n), golden.Place[uint](k/2, n), golden.Place[uint](k/4, n)
	portFill(r, a, kind)
	portFill(r, b, kind)
	portFill(r, m, kind)
	portFill(r, d, kind)
	if k%8 == 0 && k > 0 { // about every second row overflows
		b[n-1], m[n-1] = portMask, portMask
	}
	m[0] |= 1
	if k&4 != 0 {
		clear(d) // as in bigmod
	}
	if k%16 > 12 {
		b = a
	}
	inv := portInv(m[0])
	gen := append([]uint(nil), d...)
	genOver := portGeneric(gen, a, b, m, inv)
	if want, over := refLoop(d, a, b, m); golden.Diff(gen, want) != "" || genOver != over {
		t.Fatalf("n=%d k=%d: generic code gives %x %d, definition %x %d", n, k, gen, genOver, want, over)
	}
	var c *golden.Case
	if rec != nil {
		c = rec.Case(im.Name, fmt.Sprint("n", n), d, a, b, m, inv)
	}
	over := im.Fn(d, a, b, m, inv)
	if s := golden.Diff(d, gen); s != "" || over != genOver {
		t.Fatalf("%s n=%d k=%d: %s, overflow %d want %d", im.Name, n, k, s, over, genOver)
	}
	if c != nil {
		c.Out(d, over)
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		r := golden.NewRand(63)
		for _, n := range golden.Lens(13, 17, 33) {
			for k := 0; n > 0 && k < 48; k++ {
				portRun(t, rec, im, r, n, k)
			}
		}
	})
}

func TestPortLong(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		r := golden.NewRand(64)
		for n := 1; n <= 70; n++ {
			for k := 0; k < 16; k++ {
				portRun(t, nil, im, r, n, k)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{5, 9, 17, 33, 66} { // P-256, P-521, RSA-2048 with CRT, 2048 and 4096 bits
		label := fmt.Sprint("n=", n)
		r := golden.NewRand(3)
		x, y, m, d := make([]uint, n), make([]uint, n), make([]uint, n), make([]uint, n)
		portFill(r, x, 0)
		portFill(r, y, 0)
		portFill(r, m, 0)
		m[0] |= 1
		inv := portInv(m[0])
		run := func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(d, x, y, m, inv)
			}
		}
		golden.Bench(b, impls, label, 8*n, run)
		golden.Ref(b, "go", label, 8*n, func(N int) { run(portGeneric, N) })
	}
}
