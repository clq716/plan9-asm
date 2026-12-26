// Copyright 2025 Sun Yimin. All rights reserved.
// Copyright 2026 Sun Yimin. All rights reserved.
// See LICENSE for terms covering these excerpts from github.com/emmansun/gmsm/mldsa.
// Adapted from compress.go, field.go, field_bench_amd64_test.go, field_test.go, mldsa44.go.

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

const qMinus1Div2 = (q - 1) / 2

const gamma2QMinus1Div88 = (q - 1) / 88 // low-order rounding range for ML-DSA-44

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

func decompose(r fieldElement, gamma2 uint32) (r1 uint32, r0 int32) {
	r1 = compressHighBits(r, gamma2)
	r0 = int32(r) - int32(r1)*int32(gamma2)*2
	r0 -= ((int32(qMinus1Div2) - r0) >> 31) & q
	return
}

func useHint(h, r fieldElement, gamma2 uint32) fieldElement {
	r1, r0 := decompose(r, gamma2)
	if int(h) == 0 {
		return fieldElement(r1)
	}
	if gamma2 == gamma2QMinus1Div32 {
		// m = 16, thus |mod m| in the spec turns into |& 15|
		if r0 > 0 {
			return fieldElement((r1 + 1) & 15)
		}
		return fieldElement((r1 - 1) & 15)
	} else {
		// m = 44 if gamma2 = ((q - 1) / 88)
		if r0 > 0 {
			if r1 == 43 {
				return 0
			}
			return fieldElement(r1 + 1)
		} else if r1 == 0 {
			return 43
		}
		return fieldElement(r1 - 1)
	}
}

func useHintPolyGeneric(dst, h, r *ringElement, gamma2 uint32) {
	for i := range *dst {
		(*dst)[i] = useHint((*h)[i], (*r)[i], gamma2)
	}
}

var benchmarkHintSink ringElement
