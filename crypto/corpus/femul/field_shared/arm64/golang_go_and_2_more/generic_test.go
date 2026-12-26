//go:build arm64 || plan9_record

// Origin: golang/go, src/crypto/internal/fips140/edwards25519/field/fe_generic.go (BSD-3-Clause).

// Copyright (c) 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file of the Go distribution.
// crypto/internal/fips140/edwards25519/field/fe_generic.go of Go 1.26, for the benchmark comparison and a second opinion.

package field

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

func portShiftRightBy51(a portUint128) uint64 {
	return (a.hi << (64 - 51)) | (a.lo >> 51)
}

func portFeMulGeneric(v, a, b *Element) {
	a0 := a.l0
	a1 := a.l1
	a2 := a.l2
	a3 := a.l3
	a4 := a.l4

	b0 := b.l0
	b1 := b.l1
	b2 := b.l2
	b3 := b.l3
	b4 := b.l4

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

	v.l0 = rr0&portMask + portMul19(rr4>>51)
	v.l1 = rr1&portMask + rr0>>51
	v.l2 = rr2&portMask + rr1>>51
	v.l3 = rr3&portMask + rr2>>51
	v.l4 = rr4&portMask + rr3>>51
}
