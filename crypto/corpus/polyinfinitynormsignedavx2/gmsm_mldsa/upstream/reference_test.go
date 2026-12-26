// Copyright 2025 Sun Yimin. All rights reserved.
// Copyright 2026 Sun Yimin. All rights reserved.
// See LICENSE for terms covering these excerpts from github.com/emmansun/gmsm/mldsa.
// Adapted from field.go, field_bench_amd64_test.go, field_test.go, mldsa44.go.

//go:build amd64 && !purego

package mldsa

import (
	mathrand "math/rand/v2"
)

type fieldElement uint32

type ringElement [n]fieldElement

func maxUint32(a, b uint32) uint32 {
	mask := uint32(int32(a-b) >> 31)
	return a ^ ((a ^ b) & mask)
}

func absInt32(a int32) uint32 {
	mask := a >> 31
	return uint32((a ^ mask) - mask)
}

func polyInfinityNormSignedGeneric(a *[n]int32, norm int) int {
	current := uint32(norm)
	for i := range *a {
		current = maxUint32(current, absInt32((*a)[i]))
	}
	return int(current)
}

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

var benchmarkNormSink uint32
