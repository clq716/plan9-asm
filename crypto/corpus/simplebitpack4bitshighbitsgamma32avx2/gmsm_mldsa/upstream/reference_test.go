// Copyright 2025 Sun Yimin. All rights reserved.
// Copyright 2026 Sun Yimin. All rights reserved.
// See LICENSE for terms covering these excerpts from github.com/emmansun/gmsm/mldsa.
// Adapted from compress.go, encoder.go, encoder_amd64_test.go, field.go, field_test.go, mldsa44.go.

//go:build amd64 && !purego

package mldsa

import (
	mathrand "math/rand/v2"
)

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

const encodingSize4 = n * 4 / 8 // encoding size for bitlen=4

const gamma2QMinus1Div32 = (q - 1) / 32 // low-order rounding range for ML-DSA-65 and ML-DSA-87

func compressHighBits(r fieldElement, gamma2 uint32) uint32 {
	// Initial computation of r1
	r1 := int32((r + 127) >> 7)

	if gamma2 == gamma2QMinus1Div32 {
		// returns ((ceil(r / 2^7) * (2^10 + 1) + 2^21) / 2^22) mod 2^4
		r1 = (r1*1025 + (1 << 21)) >> 22
		r1 &= 15 // r1 mod 2^4
		return uint32(r1)
	} else {
		// Adjust r1 for gamma2 = (q-1)/88
		r1 = (r1*11275 + (1 << 23)) >> 24
		// Ensure r1 is within the valid range
		r1 ^= ((43 - r1) >> 31) & r1
		return uint32(r1)
	}
}

func simpleBitPack4BitsHighBitsGeneric(dst []byte, f *ringElement, gamma2 uint32) {
	for i := 0; i < n; i += 2 {
		dst[0] = uint8(compressHighBits(f[i], gamma2)) | (uint8(compressHighBits(f[i+1], gamma2)) << 4)
		dst = dst[1:]
	}
}

var benchmarkSimpleBitPack4Sink [encodingSize4]byte
