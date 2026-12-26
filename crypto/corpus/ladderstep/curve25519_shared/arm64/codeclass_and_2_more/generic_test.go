//go:build arm64 || plan9_record

// Origin: golang/go, src/crypto/internal/fips140/edwards25519/field/fe_generic.go (BSD-3-Clause).

// Copyright (c) 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file of the Go distribution.
// crypto/internal/fips140/edwards25519/field/fe_generic.go of Go 1.26, for the benchmark comparison: a ladder step built from these has the
// same work as the port, with the carry order of Go's field package.

package curve25519

import "math/bits"

const portMask uint64 = 1<<51 - 1

type portUint128 struct {
	lo, hi uint64
}

func portMul(a, b uint64) portUint128 {
	hi, lo := bits.Mul64(a, b)
	return portUint128{lo, hi}
}

func portAddMul(v portUint128, a, b uint64) portUint128 {
	hi, lo := bits.Mul64(a, b)
	lo, c := bits.Add64(lo, v.lo, 0)
	hi, _ = bits.Add64(hi, v.hi, c)
	return portUint128{lo, hi}
}

func portMul19(v uint64) uint64 {
	// Using this approach seems to yield better optimizations than *19.
	return v + (v+v<<3)<<1
}

func portAddMul19(v portUint128, a, b uint64) portUint128 {
	hi, lo := bits.Mul64(portMul19(a), b)
	lo, c := bits.Add64(lo, v.lo, 0)
	hi, _ = bits.Add64(hi, v.hi, c)
	return portUint128{lo, hi}
}

func portAddMul38(v portUint128, a, b uint64) portUint128 {
	hi, lo := bits.Mul64(portMul19(a), b*2)
	lo, c := bits.Add64(lo, v.lo, 0)
	hi, _ = bits.Add64(hi, v.hi, c)
	return portUint128{lo, hi}
}

func portShiftRightBy51(a portUint128) uint64 {
	return (a.hi << (64 - 51)) | (a.lo >> 51)
}

func portFeMulGeneric(v, a, b *[5]uint64) {
	a0 := a[0]
	a1 := a[1]
	a2 := a[2]
	a3 := a[3]
	a4 := a[4]

	b0 := b[0]
	b1 := b[1]
	b2 := b[2]
	b3 := b[3]
	b4 := b[4]

	r0 := portMul(a0, b0)
	r0 = portAddMul19(r0, a1, b4)
	r0 = portAddMul19(r0, a2, b3)
	r0 = portAddMul19(r0, a3, b2)
	r0 = portAddMul19(r0, a4, b1)

	r1 := portMul(a0, b1)
	r1 = portAddMul(r1, a1, b0)
	r1 = portAddMul19(r1, a2, b4)
	r1 = portAddMul19(r1, a3, b3)
	r1 = portAddMul19(r1, a4, b2)

	r2 := portMul(a0, b2)
	r2 = portAddMul(r2, a1, b1)
	r2 = portAddMul(r2, a2, b0)
	r2 = portAddMul19(r2, a3, b4)
	r2 = portAddMul19(r2, a4, b3)

	r3 := portMul(a0, b3)
	r3 = portAddMul(r3, a1, b2)
	r3 = portAddMul(r3, a2, b1)
	r3 = portAddMul(r3, a3, b0)
	r3 = portAddMul19(r3, a4, b4)

	r4 := portMul(a0, b4)
	r4 = portAddMul(r4, a1, b3)
	r4 = portAddMul(r4, a2, b2)
	r4 = portAddMul(r4, a3, b1)
	r4 = portAddMul(r4, a4, b0)

	c0 := portShiftRightBy51(r0)
	c1 := portShiftRightBy51(r1)
	c2 := portShiftRightBy51(r2)
	c3 := portShiftRightBy51(r3)
	c4 := portShiftRightBy51(r4)

	rr0 := r0.lo&portMask + portMul19(c4)
	rr1 := r1.lo&portMask + c0
	rr2 := r2.lo&portMask + c1
	rr3 := r3.lo&portMask + c2
	rr4 := r4.lo&portMask + c3

	v[0] = rr0&portMask + portMul19(rr4>>51)
	v[1] = rr1&portMask + rr0>>51
	v[2] = rr2&portMask + rr1>>51
	v[3] = rr3&portMask + rr2>>51
	v[4] = rr4&portMask + rr3>>51
}

func portFeSquareGeneric(v, a *[5]uint64) {
	l0 := a[0]
	l1 := a[1]
	l2 := a[2]
	l3 := a[3]
	l4 := a[4]

	r0 := portMul(l0, l0)
	r0 = portAddMul38(r0, l1, l4)
	r0 = portAddMul38(r0, l2, l3)

	r1 := portMul(l0*2, l1)
	r1 = portAddMul38(r1, l2, l4)
	r1 = portAddMul19(r1, l3, l3)

	r2 := portMul(l0*2, l2)
	r2 = portAddMul(r2, l1, l1)
	r2 = portAddMul38(r2, l3, l4)

	r3 := portMul(l0*2, l3)
	r3 = portAddMul(r3, l1*2, l2)
	r3 = portAddMul19(r3, l4, l4)

	r4 := portMul(l0*2, l4)
	r4 = portAddMul(r4, l1*2, l3)
	r4 = portAddMul(r4, l2, l2)

	c0 := portShiftRightBy51(r0)
	c1 := portShiftRightBy51(r1)
	c2 := portShiftRightBy51(r2)
	c3 := portShiftRightBy51(r3)
	c4 := portShiftRightBy51(r4)

	rr0 := r0.lo&portMask + portMul19(c4)
	rr1 := r1.lo&portMask + c0
	rr2 := r2.lo&portMask + c1
	rr3 := r3.lo&portMask + c2
	rr4 := r4.lo&portMask + c3

	v[0] = rr0&portMask + portMul19(rr4>>51)
	v[1] = rr1&portMask + rr0>>51
	v[2] = rr2&portMask + rr1>>51
	v[3] = rr3&portMask + rr2>>51
	v[4] = rr4&portMask + rr3>>51
}
