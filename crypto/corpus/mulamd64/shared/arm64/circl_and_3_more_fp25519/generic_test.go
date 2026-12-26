//go:build arm64 || plan9_record

// Origin: cloudflare/circl, math/fp25519/fp_generic.go (BSD-3-Clause).

// Copyright (c) 2019 Cloudflare. All rights reserved. BSD-3-Clause, see the LICENSE of cloudflare/circl.
// The plain Go code circl uses on machines without assembly, for comparison only.

package fp25519

import (
	"encoding/binary"
	"math/bits"
)

func portMul(z, x, y *Elt) {
	x0 := binary.LittleEndian.Uint64(x[0*8 : 1*8])
	x1 := binary.LittleEndian.Uint64(x[1*8 : 2*8])
	x2 := binary.LittleEndian.Uint64(x[2*8 : 3*8])
	x3 := binary.LittleEndian.Uint64(x[3*8 : 4*8])

	y0 := binary.LittleEndian.Uint64(y[0*8 : 1*8])
	y1 := binary.LittleEndian.Uint64(y[1*8 : 2*8])
	y2 := binary.LittleEndian.Uint64(y[2*8 : 3*8])
	y3 := binary.LittleEndian.Uint64(y[3*8 : 4*8])

	yi := y0
	h0, l0 := bits.Mul64(x0, yi)
	h1, l1 := bits.Mul64(x1, yi)
	h2, l2 := bits.Mul64(x2, yi)
	h3, l3 := bits.Mul64(x3, yi)

	z0 := l0
	a0, c0 := bits.Add64(h0, l1, 0)
	a1, c1 := bits.Add64(h1, l2, c0)
	a2, c2 := bits.Add64(h2, l3, c1)
	a3, _ := bits.Add64(h3, 0, c2)

	yi = y1
	h0, l0 = bits.Mul64(x0, yi)
	h1, l1 = bits.Mul64(x1, yi)
	h2, l2 = bits.Mul64(x2, yi)
	h3, l3 = bits.Mul64(x3, yi)

	z1, c0 := bits.Add64(a0, l0, 0)
	h0, c1 = bits.Add64(h0, l1, c0)
	h1, c2 = bits.Add64(h1, l2, c1)
	h2, c3 := bits.Add64(h2, l3, c2)
	h3, _ = bits.Add64(h3, 0, c3)

	a0, c0 = bits.Add64(a1, h0, 0)
	a1, c1 = bits.Add64(a2, h1, c0)
	a2, c2 = bits.Add64(a3, h2, c1)
	a3, _ = bits.Add64(0, h3, c2)

	yi = y2
	h0, l0 = bits.Mul64(x0, yi)
	h1, l1 = bits.Mul64(x1, yi)
	h2, l2 = bits.Mul64(x2, yi)
	h3, l3 = bits.Mul64(x3, yi)

	z2, c0 := bits.Add64(a0, l0, 0)
	h0, c1 = bits.Add64(h0, l1, c0)
	h1, c2 = bits.Add64(h1, l2, c1)
	h2, c3 = bits.Add64(h2, l3, c2)
	h3, _ = bits.Add64(h3, 0, c3)

	a0, c0 = bits.Add64(a1, h0, 0)
	a1, c1 = bits.Add64(a2, h1, c0)
	a2, c2 = bits.Add64(a3, h2, c1)
	a3, _ = bits.Add64(0, h3, c2)

	yi = y3
	h0, l0 = bits.Mul64(x0, yi)
	h1, l1 = bits.Mul64(x1, yi)
	h2, l2 = bits.Mul64(x2, yi)
	h3, l3 = bits.Mul64(x3, yi)

	z3, c0 := bits.Add64(a0, l0, 0)
	h0, c1 = bits.Add64(h0, l1, c0)
	h1, c2 = bits.Add64(h1, l2, c1)
	h2, c3 = bits.Add64(h2, l3, c2)
	h3, _ = bits.Add64(h3, 0, c3)

	z4, c0 := bits.Add64(a1, h0, 0)
	z5, c1 := bits.Add64(a2, h1, c0)
	z6, c2 := bits.Add64(a3, h2, c1)
	z7, _ := bits.Add64(0, h3, c2)

	portRed64(z, z0, z1, z2, z3, z4, z5, z6, z7)
}

func portRed64(z *Elt, x0, x1, x2, x3, x4, x5, x6, x7 uint64) {
	h0, l0 := bits.Mul64(x4, 38)
	h1, l1 := bits.Mul64(x5, 38)
	h2, l2 := bits.Mul64(x6, 38)
	h3, l3 := bits.Mul64(x7, 38)

	l1, c0 := bits.Add64(h0, l1, 0)
	l2, c1 := bits.Add64(h1, l2, c0)
	l3, c2 := bits.Add64(h2, l3, c1)
	l4, _ := bits.Add64(h3, 0, c2)

	l0, c0 = bits.Add64(l0, x0, 0)
	l1, c1 = bits.Add64(l1, x1, c0)
	l2, c2 = bits.Add64(l2, x2, c1)
	l3, c3 := bits.Add64(l3, x3, c2)
	l4, _ = bits.Add64(l4, 0, c3)

	_, l4 = bits.Mul64(l4, 38)
	l0, c0 = bits.Add64(l0, l4, 0)
	z1, c1 := bits.Add64(l1, 0, c0)
	z2, c2 := bits.Add64(l2, 0, c1)
	z3, c3 := bits.Add64(l3, 0, c2)
	z0, _ := bits.Add64(l0, (-c3)&38, 0)

	binary.LittleEndian.PutUint64(z[0*8:1*8], z0)
	binary.LittleEndian.PutUint64(z[1*8:2*8], z1)
	binary.LittleEndian.PutUint64(z[2*8:3*8], z2)
	binary.LittleEndian.PutUint64(z[3*8:4*8], z3)
}
