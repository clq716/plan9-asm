// Copyright 2025 Sun Yimin. All rights reserved.
// See LICENSE for terms covering these excerpts from github.com/emmansun/gmsm/mldsa.
// Adapted from field.go, field_test.go, mldsa44.go.

//go:build amd64 && !purego

package mldsa

import (
	mathrand "math/rand/v2"
	"unsafe"
)

func fieldReduceOnce(a uint32) fieldElement {
	x := a - q
	// If x underflowed, then x >= 2^32 - q > 2^31, so the top bit is set.
	x += (x >> 31) * q
	return fieldElement(x)
}

func fieldAdd(a, b fieldElement) fieldElement {
	x := uint32(a + b)
	return fieldReduceOnce(x)
}

func fieldReduce(a uint64) fieldElement {
	// See FIPS 204, Algorithm 49, MontgomeryReduce()
	t := uint32(a) * qNegInv
	return fieldReduceOnce(uint32((a + uint64(t)*q) >> 32))
}

func fieldMul(a, b fieldElement) fieldElement {
	x := uint64(a) * uint64(b)
	return fieldReduce(x)
}

type ringElement [n]fieldElement

func nttMatRowVecMulGeneric(dst, vec, matRow *nttElement, len int) {
	vecSlice := unsafe.Slice(vec, len)
	matSlice := unsafe.Slice(matRow, len)

	for i := range n {
		acc := fieldMul(vecSlice[0][i], matSlice[0][i])
		for j := 1; j < len; j++ {
			acc = fieldAdd(acc, fieldMul(vecSlice[j][i], matSlice[j][i]))
		}
		dst[i] = acc
	}
}

const qNegInv = uint32(4236238847) // -q⁻¹ mod 2³² (q * qNegInv ≡ -1 mod 2³²)

func randomRingElement() ringElement {
	var r ringElement
	for i := range r {
		r[i] = fieldElement(mathrand.IntN(q))
	}
	return r
}

const q = 8380417 // 2²³ - 2¹³ + 1
