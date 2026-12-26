// Copyright 2025 Sun Yimin. All rights reserved.
// Copyright 2026 Sun Yimin. All rights reserved.
// See LICENSE for terms covering these excerpts from github.com/emmansun/gmsm/mldsa.
// Adapted from field.go, field_bench_amd64_test.go, field_test.go, mldsa44.go.

//go:build amd64 && !purego

package mldsa

import (
	mathrand "math/rand/v2"
)

type ringElement [n]fieldElement

func maxUint32(a, b uint32) uint32 {
	mask := uint32(int32(a-b) >> 31)
	return a ^ ((a ^ b) & mask)
}

func infinityNorm(a fieldElement) uint32 {
	x := uint32(a)
	y := q - x
	mask := uint32((int32(qMinus1Div2) - int32(x)) >> 31)
	return x ^ ((x ^ y) & mask)
}

func polyInfinityNormGeneric[T ~[n]fieldElement](a *T, norm int) int {
	current := uint32(norm)
	for i := range *a {
		current = maxUint32(current, infinityNorm((*a)[i]))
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
