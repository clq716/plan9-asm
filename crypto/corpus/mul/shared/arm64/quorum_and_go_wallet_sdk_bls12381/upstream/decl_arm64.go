// Origin: Consensys-Incorporated/gnark-crypto, field/asm/element_6w/element_6w_arm64.s (Apache-2.0).

// Copyright 2020-2025 Consensys Software Inc.
// Licensed under the Apache License, Version 2.0. See the LICENSE file of consensys/gnark-crypto.

// Package upstream holds the multiplication of gnark-crypto as the baseline for the
// benchmark of the port in the parent directory.
package upstream

type Element [6]uint64

const qInvNeg = 0x89f3fffcfffcfffd

var qElement = Element{
	0xb9feffffffffaaab, 0x1eabfffeb153ffff, 0x6730d2a0f6b0f624,
	0x64774b84f38512bf, 0x4b1ba7b6434bacd7, 0x1a0111ea397fe69a,
}

// Mul sets res = x*y*2^-384 mod p for x, y < p.
//
//go:noescape
func Mul(res, x, y *Element)
