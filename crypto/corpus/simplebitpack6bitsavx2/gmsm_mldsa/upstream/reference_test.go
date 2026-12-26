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

const encodingSize6 = n * 6 / 8 // encoding size for bitlen=6

func simpleBitPack6BitsGeneric(dst []byte, f *ringElement) {
	for i := 0; i < n; i += 4 {
		var x uint64
		x = uint64(f[i])
		x |= uint64(f[i+1]) << 6
		x |= uint64(f[i+2]) << 12
		x |= uint64(f[i+3]) << 18
		dst[2] = uint8(x >> 16)
		dst[0] = uint8(x)
		dst[1] = uint8(x >> 8)

		dst = dst[3:]
	}
}

var benchmarkSimpleBitPack6Sink [encodingSize6]byte
