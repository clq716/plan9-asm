// Copyright 2025 Sun Yimin. All rights reserved.
// Copyright 2026 Sun Yimin. All rights reserved.
// See LICENSE for terms covering these excerpts from github.com/emmansun/gmsm/mldsa.
// Adapted from encoder.go, encoder_amd64_test.go, field.go, field_test.go, mldsa44.go.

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

func simpleBitPack4BitsGeneric(dst []byte, f *ringElement) {
	for i := 0; i < n; i += 2 {
		dst[0] = uint8(f[i]) | (uint8(f[i+1]) << 4)
		dst = dst[1:]
	}
}

var benchmarkSimpleBitPack4Sink [encodingSize4]byte
