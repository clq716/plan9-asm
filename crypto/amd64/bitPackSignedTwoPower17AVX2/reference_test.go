// Copyright 2025 Sun Yimin. All rights reserved.
// Copyright 2026 Sun Yimin. All rights reserved.
// See LICENSE for terms covering these excerpts from github.com/emmansun/gmsm/mldsa.
// Adapted from encoder.go, encoder_amd64_test.go, field.go, field_test.go, mldsa44.go.

//go:build amd64 && !purego

package mldsa

import (
	mathrand "math/rand/v2"
)

func fieldReduceOnce(a uint32) fieldElement {
	x := a - q
	// If x underflowed, then x >= 2^32 - q > 2^31, so the top bit is set.
	x += (x >> 31) * q
	return fieldElement(x)
}

func fieldSub(a, b fieldElement) fieldElement {
	x := uint32(a - b + q)
	return fieldReduceOnce(x)
}

type ringElement [n]fieldElement

func randomRingElement() ringElement {
	var r ringElement
	for i := range r {
		r[i] = fieldElement(mathrand.IntN(q))
	}
	return r
}

const n = 256 // # of coefficients in the polynomials

const q = 8380417 // 2²³ - 2¹³ + 1

const encodingSize18 = n * 18 / 8 // encoding size for bitlen=18

func bitPackSignedTwoPower17Generic(dst []byte, f *ringElement) {
	const r = 131072 // 2^17
	for i := 0; i < n; i += 4 {
		var x1, x2 uint64
		x1 = uint64(fieldSub(r, f[i]))
		x1 |= uint64(fieldSub(r, f[i+1])) << 18
		x1 |= uint64(fieldSub(r, f[i+2])) << 36
		x2 = uint64(fieldSub(r, f[i+3]))
		x1 |= x2 << 54
		x2 >>= 10

		dst[8] = uint8(x2)
		dst[0] = uint8(x1)
		dst[1] = uint8(x1 >> 8)
		dst[2] = uint8(x1 >> 16)
		dst[3] = uint8(x1 >> 24)
		dst[4] = uint8(x1 >> 32)
		dst[5] = uint8(x1 >> 40)
		dst[6] = uint8(x1 >> 48)
		dst[7] = uint8(x1 >> 56)
		dst = dst[9:]
	}
}

var benchmarkBitPackSink []byte
