//go:build arm64 || plan9_record

// Origin: cloudflare/circl, ecc/fourq/fp_generic.go (BSD-3-Clause).

// Copyright (c) 2019 Cloudflare. All rights reserved. BSD-3-Clause, see the LICENSE of cloudflare/circl.
// The plain Go code circl uses on machines without assembly (portAdd, portSub,
// portMul), and generators of test operands.

package fourq

import (
	"encoding/binary"
	"math/big"
	"math/bits"
	"math/rand/v2"
)

const portMask = 1<<63 - 1

var portP = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 127), big.NewInt(1))

func portGet(e *Fp) (lo, hi uint64) {
	return binary.LittleEndian.Uint64(e[:8]), binary.LittleEndian.Uint64(e[8:])
}

func portElt(lo, hi uint64) (e Fp) {
	binary.LittleEndian.PutUint64(e[:8], lo)
	binary.LittleEndian.PutUint64(e[8:], hi)
	return e
}

func portBig(e *Fp) *big.Int {
	var b [16]byte
	for i := range b {
		b[15-i] = e[i]
	}
	return new(big.Int).SetBytes(b[:])
}

// portFromBig returns v mod p in the range [0, p).
func portFromBig(v *big.Int) (e Fp) {
	b := new(big.Int).Mod(v, portP).FillBytes(make([]byte, 16))
	for i := range b {
		e[15-i] = b[i]
	}
	return e
}

// portCanon replaces p, the second encoding of zero, by 0.
func portCanon(e Fp) Fp {
	if lo, hi := portGet(&e); lo == ^uint64(0) && hi == portMask {
		return Fp{}
	}
	return e
}

func portAdd(c, a, b *Fp) {
	a0, a1 := portGet(a)
	b0, b1 := portGet(b)
	c0, x := bits.Add64(a0, b0, 0)
	c1, _ := bits.Add64(a1, b1, x)
	c1, x = bits.Add64(c1, c1, 0)
	c0, x = bits.Add64(c0, 0, x)
	c1, _ = bits.Add64(c1>>1, 0, x)
	binary.LittleEndian.PutUint64(c[:8], c0)
	binary.LittleEndian.PutUint64(c[8:], c1)
}

func portSub(c, a, b *Fp) {
	a0, a1 := portGet(a)
	b0, b1 := portGet(b)
	c0, x := bits.Sub64(a0, b0, 0)
	c1, _ := bits.Sub64(a1, b1, x)
	c1, x = bits.Add64(c1, c1, 0)
	c0, x = bits.Sub64(c0, 0, x)
	c1, _ = bits.Sub64(c1>>1, 0, x)
	binary.LittleEndian.PutUint64(c[:8], c0)
	binary.LittleEndian.PutUint64(c[8:], c1)
}

func portMul(c, a, b *Fp) {
	a0, a1 := portGet(a)
	b0, b1 := portGet(b)
	c1, c0 := bits.Mul64(a0, b0)
	hi, lo := bits.Mul64(a0, b1)
	c0, x := bits.Add64(c0, hi<<1, 0)
	c1, x = bits.Add64(c1, lo, x)
	c2, _ := bits.Add64(0, 0, x)

	hi, lo = bits.Mul64(a1, b0)
	c0, x = bits.Add64(c0, hi<<1, 0)
	c1, x = bits.Add64(c1, lo, x)
	c2, _ = bits.Add64(c2, 0, x)

	hi, lo = bits.Mul64(a1, b1)
	lo, x = bits.Add64(lo, lo, 0)
	hi, _ = bits.Add64(hi, hi, x)

	c0, x = bits.Add64(c0, lo, 0)
	c1, x = bits.Add64(c1, hi, x)
	c2, _ = bits.Add64(c2, 0, x)

	c1, x = bits.Add64(c1, c1, 0)
	c0, x = bits.Add64(c0, c2<<1, x)
	c1, _ = bits.Add64(c1>>1, 0, x)

	c1, x = bits.Add64(c1, c1, 0)
	c0, x = bits.Add64(c0, 0, x)
	c1, _ = bits.Add64(c1>>1, 0, x)
	binary.LittleEndian.PutUint64(c[:8], c0)
	binary.LittleEndian.PutUint64(c[8:], c1)
}

// Limb values that make carries and borrows run through the whole number.
var portLimbs = []uint64{0, 1, 2, 3, 1 << 62, 1 << 63, 1<<63 - 1, 1<<63 - 2, ^uint64(0), ^uint64(0) - 1, ^uint64(0) - 2}

// portRandom returns an operand in [0, p]; with edge its limbs are extreme values.
func portRandom(r *rand.Rand, edge bool) Fp {
	lo, hi := r.Uint64(), r.Uint64()
	if edge {
		if r.IntN(5) > 0 {
			lo = portLimbs[r.IntN(len(portLimbs))]
		}
		if r.IntN(5) > 0 {
			hi = portLimbs[r.IntN(len(portLimbs))]
		}
	}
	return portElt(lo, hi&portMask)
}

// portNear returns k or p-k for a small k.
func portNear(r *rand.Rand) Fp {
	k := uint64(r.IntN(6))
	if r.IntN(2) == 0 {
		return portElt(k, 0)
	}
	return portElt(^k, portMask)
}

// portOver returns t/b mod p, or 0 if b is 0 mod p.
func portOver(t *big.Int, b *Fp) Fp {
	inv := new(big.Int).ModInverse(portBig(b), portP)
	if inv == nil {
		return Fp{}
	}
	return portFromBig(inv.Mul(inv, t))
}
